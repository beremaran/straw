package egress

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (e *Executor) httpClient(ctx context.Context, deploymentID string, target target, start *strawpb.RequestStart) (*http.Transport, *http.Client, bool, upstreamPoolKey, bool) {
	remote := start.GetDestinationPolicy().GetResolutionMode() == strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE
	if !remote && e.pool != nil && e.pool.enabled {
		key, failure := e.poolKey(ctx, deploymentID, target, start)
		if failure == nil {
			tr := e.pool.transport(key)

			return tr, &http.Client{
				Transport: tr,
				CheckRedirect: func(*http.Request, []*http.Request) error {
					return http.ErrUseLastResponse
				},
			}, true, key, true
		}
	}

	dial := func(ctx context.Context, network, address string) (net.Conn, error) {
		if remote {
			if !proxyDialTargetMatches(address, target) {
				return nil, upstreamProxyInstructionFailure()
			}

			conn, failure := e.upstreamProxy.Open(ctx, start.GetUpstreamProxy(), target.host, target.port)
			if failure != nil {
				return nil, failure
			}

			return conn, nil
		}

		return e.dialValidated(ctx, network, address, start.GetDestinationPolicy())
	}
	tr := NewP0Transport(dial)

	useHTTP2 := e.http2Enabled && schemeFromURL(start.GetUrl()) == schemeHTTPS && !e.isHTTP11Only(target.host)

	e.configureHTTP2(tr, useHTTP2, target.host, nil, dial)

	return tr, &http.Client{
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}, false, upstreamPoolKey{}, false
}

func (e *Executor) isHTTP11Only(host string) bool {
	return e.http11Cache.has(host, e.now())
}

func (e *Executor) cacheHTTP11Only(host string) {
	e.http11Cache.store(host, e.now().Add(e.fallbackCacheTTL))
}

func (e *Executor) configureHTTP2(tr *http.Transport, useHTTP2 bool, host string, onFallback func(), dialContext func(context.Context, string, string) (net.Conn, error)) {
	e.setupTLSClientConfig(tr, host)

	if !useHTTP2 {
		tr.ForceAttemptHTTP2 = false
		tr.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}

		return
	}

	tr.ForceAttemptHTTP2 = true
	tr.TLSNextProto = nil
	tr.DialTLSContext = e.makeDialTLSContext(host, onFallback, dialContext)
}

func (e *Executor) setupTLSClientConfig(tr *http.Transport, host string) {
	if tr.TLSClientConfig == nil {
		tr.TLSClientConfig = &tls.Config{
			ServerName: host,
			RootCAs:    e.rootCAs,
		}

		if e.insecureSkipVerify {
			tr.TLSClientConfig.InsecureSkipVerify = true
		}
	} else {
		tr.TLSClientConfig.ServerName = host
		tr.TLSClientConfig.RootCAs = e.rootCAs

		if e.insecureSkipVerify {
			tr.TLSClientConfig.InsecureSkipVerify = true
		}
	}
}

func (e *Executor) makeDialTLSContext(host string, onFallback func(), dialContext func(context.Context, string, string) (net.Conn, error)) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		rawConn, err := dialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}

		tlsConfig := &tls.Config{
			ServerName: host,
			NextProtos: []string{"h2", profileHTTP11},
			RootCAs:    e.rootCAs,
		}

		if e.insecureSkipVerify {
			tlsConfig.InsecureSkipVerify = true
		}

		tlsConn := tls.Client(rawConn, tlsConfig)

		err = tlsConn.HandshakeContext(ctx)
		if err != nil {
			_ = rawConn.Close()

			return nil, fmt.Errorf("tls handshake failed: %w", err)
		}

		negotiated := tlsConn.ConnectionState().NegotiatedProtocol

		if negotiated == profileHTTP11 || negotiated == "" {
			e.cacheHTTP11Only(host)

			if onFallback != nil {
				onFallback()
			}
		}

		return tlsConn, nil
	}
}
