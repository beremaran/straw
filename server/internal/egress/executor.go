package egress

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"maps"
	"net"
	"net/http"
	"time"

	utls "github.com/bogdanfinn/utls"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	sdkegress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/upstreamproxy"
)

const (
	schemeHTTPS = "https"

	injectionFactFailed     = "header_injection_failed"
	invalidRequestStartFact = "invalid_request_start"
	invalidDestinationFact  = "invalid_destination_policy"
	unsupportedModeFact     = "unsupported_resolution_mode"
	dnsDeniedIPFact         = "dns_denied_ip"
	hostDeniedSuffixFact    = "host_denied_suffix"
	cnameDeniedSuffixFact   = "cname_denied_suffix"
	cnameLookupFailedFact   = "cname_lookup_failed"
	dnsNoRecordsFact        = "dns_no_records"
	tcpRefusedFact          = "tcp_refused"
	tlsHandshakeFailedFact  = "tls_handshake_failed"
	deadlineExceededFact    = "deadline_exceeded_total"
	upstreamResetFact       = "upstream_reset_before_headers"
	executorInternalFact    = "executor_internal_error"
	unsupportedFingerprint  = "unsupported_fingerprint_profile"
	requestCancelledFact    = "request_cancelled"
	opSet                   = strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_SET
	opAppend                = strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_APPEND
	opRemove                = strawpb.InjectionOperationType_INJECTION_OPERATION_TYPE_REMOVE
	defaultHTTPPort         = "80"
	defaultHTTPSPort        = "443"
	responseFrameDataBytes  = sdkegress.ResponseFrameDataBytes
	profileHTTP11           = "http/1.1"
	httpProtocol11          = "HTTP/1.1"
	httpProtocol20          = "HTTP/2.0"
)

type Resolver interface {
	LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error)

	LookupCNAME(ctx context.Context, host string) ([]string, error)
}
type ExecutorOptions struct {
	Resolver              Resolver
	DialContext           func(context.Context, string, string) (net.Conn, error)
	Pool                  UpstreamConnectionPoolOptions
	HTTP2Enabled          bool
	FallbackCacheTTL      time.Duration
	RootCAs               *x509.CertPool
	insecureSkipVerify    bool
	BodyRefHTTPClient     *http.Client
	Now                   func() time.Time
	Metrics               *Metrics
	UpstreamProxyProfiles map[string]upstreamproxy.Profile
	UpstreamProxyPools    map[string]string
}
type Executor struct {
	resolver              Resolver
	dialContext           func(context.Context, string, string) (net.Conn, error)
	pool                  *upstreamConnectionPool
	http2Enabled          bool
	fallbackCacheTTL      time.Duration
	http11Cache           http11FallbackCache
	rootCAs               *x509.CertPool
	insecureSkipVerify    bool
	bodyRefHTTPClient     *http.Client
	profileSessionCaches  map[string]utls.ClientSessionCache
	upstreamProxyProfiles map[string]upstreamproxy.Profile
	upstreamProxyPools    map[string]string
	upstreamProxy         *upstreamProxyConnector
	now                   func() time.Time
	metrics               *Metrics
}
type UpstreamConnectionPoolOptions struct {
	Enabled             bool
	MaxIdleConnsPerHost int
	IdleTimeout         time.Duration
	MaxLifetime         time.Duration
}

func NewExecutor(opts ExecutorOptions) *Executor {
	resolver := opts.Resolver
	if resolver == nil {
		resolver = defaultResolver{resolver: net.DefaultResolver}
	}

	dialContext := opts.DialContext
	if dialContext == nil {
		dialContext = (&net.Dialer{}).DialContext
	}

	profiles := make(map[string]upstreamproxy.Profile, len(opts.UpstreamProxyProfiles))
	maps.Copy(profiles, opts.UpstreamProxyProfiles)

	pools := make(map[string]string, len(opts.UpstreamProxyPools))
	maps.Copy(pools, opts.UpstreamProxyPools)

	exec := &Executor{
		resolver:              resolver,
		dialContext:           dialContext,
		http2Enabled:          opts.HTTP2Enabled,
		fallbackCacheTTL:      opts.FallbackCacheTTL,
		rootCAs:               opts.RootCAs,
		insecureSkipVerify:    opts.insecureSkipVerify,
		bodyRefHTTPClient:     opts.BodyRefHTTPClient,
		profileSessionCaches:  newProfileSessionCaches(),
		upstreamProxyProfiles: profiles,
		upstreamProxyPools:    pools,
		now:                   opts.Now,
		metrics:               opts.Metrics,
	}

	if exec.now == nil {
		exec.now = time.Now
	}

	exec.pool = newUpstreamConnectionPool(opts.Pool, dialContext, exec)
	exec.upstreamProxy = newUpstreamProxyConnector(profiles, dialContext, opts.RootCAs)

	return exec
}

func NewP0Transport(dialContext func(context.Context, string, string) (net.Conn, error)) *http.Transport {
	if dialContext == nil {
		dialContext = (&net.Dialer{}).DialContext
	}

	return &http.Transport{
		Proxy:             nil,
		DialContext:       dialContext,
		DisableKeepAlives: true,
		ForceAttemptHTTP2: false,
		TLSNextProto:      map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
}

func NewPooledTransport(dialContext func(context.Context, string, string) (net.Conn, error), maxIdle int, idleTimeout time.Duration) *http.Transport {
	tr := NewP0Transport(dialContext)
	tr.DisableKeepAlives = false
	tr.MaxIdleConnsPerHost = maxIdle
	tr.IdleConnTimeout = idleTimeout

	return tr
}

func (e *Executor) CloseIdleConnections() {
	if e.pool == nil {
		return
	}

	e.pool.closeIdleConnections()
}

func (e *Executor) Execute(ctx context.Context, start *strawpb.RequestStart, body []byte, attempt uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	return e.ExecuteWithDeployment(ctx, "", start, body, attempt, send)
}

func (e *Executor) ExecuteWithDeployment(ctx context.Context, deploymentID string, start *strawpb.RequestStart, body []byte, _ uint32, send func(*strawpb.StreamFrame)) []*strawpb.StreamFrame {
	started := e.now()
	frames := e.executeWithDeployment(ctx, deploymentID, start, body, send)

	e.metrics.AddRequestBytes(uint64FromInt(len(body)))
	e.metrics.ObserveRequest(terminalErrorCode(frames), e.now().Sub(started))

	return frames
}
