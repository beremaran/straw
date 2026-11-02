package egress

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const (
	testUpstreamProxyID       = "proxy-profile"
	testUpstreamProxyPool     = "proxy-pool"
	testUpstreamProxyUsername = "account"
	testUpstreamProxyEnv      = "TEST_PROXY_USERNAME"
	testUpstreamProxyEndpoint = "http://proxy.test:8080"
	testUpstreamProxyRegion   = "nsw"
	testUpstreamProxyIPType   = "residential"
	testUpstreamProxySession  = "0123456789abcdef0123456789abcdef"
)

func TestResolveUpstreamProxyProfilesRendersProviderStyles(t *testing.T) {
	t.Setenv(testUpstreamProxyEnv, testUpstreamProxyUsername)
	t.Setenv("TEST_PROXY_PASSWORD", "secret")

	instruction := &strawpb.UpstreamProxyInstruction{
		ProviderSessionId: testUpstreamProxySession,
		Country:           "NZ",
	}
	tests := map[string]struct {
		template string
		want     string
	}{
		"bright-data": {
			template: "{{.Username}}{{if .Country}}-country-{{lower .Country}}{{end}}{{if .Session}}-session-{{.Session}}{{end}}",
			want:     "account-country-nz-session-0123456789abcdef0123456789abcdef",
		},
		"oxylabs": {
			template: "{{.Username}}{{if .Country}}-cc-{{upper .Country}}{{end}}{{if .Session}}-sessid-{{.Session}}{{end}}",
			want:     "account-cc-NZ-sessid-0123456789abcdef0123456789abcdef",
		},
		"apify": {
			template: "{{.Username}}{{if .Session}},session-{{.Session}}{{end}}{{if .Country}},country-{{upper .Country}}{{end}}",
			want:     "account,session-0123456789abcdef0123456789abcdef,country-NZ",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			profiles, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{
				ID:       testUpstreamProxyID,
				Endpoint: testUpstreamProxyEndpoint,
				Auth: UpstreamProxyAuthConfig{
					Type:             upstreamProxyAuthBasic,
					UsernameEnv:      testUpstreamProxyEnv,
					PasswordEnv:      "TEST_PROXY_PASSWORD",
					UsernameTemplate: test.template,
				},
				Defaults: UpstreamProxyDefaults{Country: "AU", Region: testUpstreamProxyRegion, IPType: testUpstreamProxyIPType},
			}}, UpstreamProxyCapabilities{})
			if err != nil {
				t.Fatalf("ResolveUpstreamProxyProfiles() error = %v", err)
			}

			got, err := profiles[testUpstreamProxyID].renderUsername(instruction)
			if err != nil {
				t.Fatalf("renderUsername() error = %v", err)
			}
			if got != test.want {
				t.Fatalf("rendered username = %q, want %q", got, test.want)
			}
		})
	}
}

func TestResolveUpstreamProxyProfilesOptionalFieldsAndEmptyPassword(t *testing.T) {
	t.Setenv(testUpstreamProxyEnv, testUpstreamProxyUsername)
	t.Setenv("TEST_PROXY_EMPTY_PASSWORD", "")

	profiles, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{
		ID:       testUpstreamProxyID,
		Endpoint: "https://proxy.test:443",
		Auth: UpstreamProxyAuthConfig{
			Type:             upstreamProxyAuthBasic,
			UsernameEnv:      testUpstreamProxyEnv,
			PasswordEnv:      "TEST_PROXY_EMPTY_PASSWORD",
			UsernameTemplate: "{{.Username}}{{if .Session}}-session-{{.Session}}{{end}}{{if .Region}}-region-{{lower .Region}}{{end}}",
		},
	}}, UpstreamProxyCapabilities{})
	if err != nil {
		t.Fatalf("ResolveUpstreamProxyProfiles() error = %v", err)
	}

	profile := profiles[testUpstreamProxyID]
	username, err := profile.renderUsername(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if username != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want optional segments omitted", username)
	}
	authorization, err := profile.proxyAuthorization(&strawpb.UpstreamProxyInstruction{})
	if err != nil {
		t.Fatalf("proxyAuthorization() error = %v", err)
	}
	if authorization != "Basic "+base64.StdEncoding.EncodeToString([]byte("account:")) {
		t.Fatalf("authorization = %q, want Basic account with empty password", authorization)
	}
}

func TestResolveUpstreamProxyProfilesDefaultsUsernameTemplate(t *testing.T) {
	var logs bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previousLogger) })

	t.Setenv("TEST_PROXY_DEFAULT_USERNAME", testUpstreamProxyUsername)

	profiles, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth: UpstreamProxyAuthConfig{
			Type:        upstreamProxyAuthBasic,
			UsernameEnv: "TEST_PROXY_DEFAULT_USERNAME",
		},
	}}, UpstreamProxyCapabilities{})
	if err != nil {
		t.Fatalf("ResolveUpstreamProxyProfiles() error = %v", err)
	}
	if strings.Contains(logs.String(), "discards provider session") {
		t.Fatalf("profile validation logged a provider session warning: %s", logs.String())
	}

	got, err := profiles[testUpstreamProxyID].renderUsername(&strawpb.UpstreamProxyInstruction{ProviderSessionId: "session-one"})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if got != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want %q", got, testUpstreamProxyUsername)
	}

	got, err = profiles[testUpstreamProxyID].renderUsername(&strawpb.UpstreamProxyInstruction{ProviderSessionId: "session-two"})
	if err != nil {
		t.Fatalf("renderUsername() error = %v", err)
	}
	if got != testUpstreamProxyUsername {
		t.Fatalf("rendered username = %q, want %q when the session changes", got, testUpstreamProxyUsername)
	}
}

func TestResolveUpstreamProxyProfilesValidatesStaticConfig(t *testing.T) {
	valid := UpstreamProxyConfig{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth:     UpstreamProxyAuthConfig{Type: upstreamProxyAuthNone},
	}
	tests := map[string]func(*UpstreamProxyConfig){
		"empty id": func(profile *UpstreamProxyConfig) {
			profile.ID = ""
		},
		"invalid id": func(profile *UpstreamProxyConfig) {
			profile.ID = "bad profile"
		},
		"oversized id": func(profile *UpstreamProxyConfig) {
			profile.ID = strings.Repeat("x", strawpb.MaxUpstreamProxyIDBytes+1)
		},
		"empty endpoint": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = ""
		},
		"unsupported endpoint scheme": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "socks5://proxy.test:1080"
		},
		"endpoint without hostname": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://:8080"
		},
		"endpoint without port": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://proxy.test"
		},
		"endpoint with oversized port": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://proxy.test:65536"
		},
		"endpoint with zero port": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://proxy.test:0"
		},
		"endpoint with userinfo": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://user:secret@proxy.test:8080"
		},
		"endpoint with path": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = testUpstreamProxyEndpoint + "/connect"
		},
		"endpoint with query": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = testUpstreamProxyEndpoint + "?x=1"
		},
		"endpoint with fragment": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = testUpstreamProxyEndpoint + "#fragment"
		},
		"oversized endpoint": func(profile *UpstreamProxyConfig) {
			profile.Endpoint = "http://" + strings.Repeat("x", strawpb.MaxUpstreamProxyEndpointBytes) + ":80"
		},
		"unsupported auth": func(profile *UpstreamProxyConfig) {
			profile.Auth.Type = "bearer"
		},
		"none with credentials": func(profile *UpstreamProxyConfig) {
			profile.Auth.UsernameEnv = testUpstreamProxyEnv
		},
		"invalid default country": func(profile *UpstreamProxyConfig) {
			profile.Defaults.Country = "au"
		},
		"default region whitespace": func(profile *UpstreamProxyConfig) {
			profile.Defaults.Region = " " + testUpstreamProxyRegion
		},
		"default region invalid utf8": func(profile *UpstreamProxyConfig) {
			profile.Defaults.Region = string([]byte{0xff})
		},
		"default region control": func(profile *UpstreamProxyConfig) {
			profile.Defaults.Region = testUpstreamProxyRegion + "\n"
		},
		"oversized default ip type": func(profile *UpstreamProxyConfig) {
			profile.Defaults.IPType = strings.Repeat("x", strawpb.MaxUpstreamProxyRegionBytes+1)
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			profile := valid
			mutate(&profile)

			_, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{profile}, UpstreamProxyCapabilities{})
			if err == nil {
				t.Fatal("ResolveUpstreamProxyProfiles() error = nil, want rejection")
			}
		})
	}

	t.Run("duplicate profile", func(t *testing.T) {
		_, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{valid, valid}, UpstreamProxyCapabilities{})
		if err == nil {
			t.Fatal("ResolveUpstreamProxyProfiles() error = nil, want duplicate rejection")
		}
	})
}

func TestResolveUpstreamProxyProfilesPreservesEndpointParseCause(t *testing.T) {
	const invalidEndpoint = "http://[::1"
	_, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{
		ID:       testUpstreamProxyID,
		Endpoint: invalidEndpoint,
		Auth:     UpstreamProxyAuthConfig{Type: upstreamProxyAuthNone},
	}}, UpstreamProxyCapabilities{})
	if err == nil {
		t.Fatal("ResolveUpstreamProxyProfiles() error = nil, want invalid endpoint")
	}

	var parseErr *url.Error
	if !errors.As(err, &parseErr) {
		t.Fatalf("ResolveUpstreamProxyProfiles() error = %v, want wrapped URL parse cause", err)
	}
	if parseErr.URL != invalidEndpoint {
		t.Fatalf("URL parse error URL = %q, want %q", parseErr.URL, invalidEndpoint)
	}

	var proxyErr *upstreamProxyError
	if !errors.As(err, &proxyErr) {
		t.Fatalf("ResolveUpstreamProxyProfiles() error = %v, want upstream proxy error", err)
	}
	if proxyErr.ProfileID != testUpstreamProxyID || proxyErr.Reason != upstreamProxyReasonEndpointInvalid {
		t.Fatalf("upstream proxy error = %+v, want profile %q and reason %q", proxyErr, testUpstreamProxyID, upstreamProxyReasonEndpointInvalid)
	}
}

func TestResolveUpstreamProxyProfilesRejectsDefaultsOutsideCapabilities(t *testing.T) {
	profile := UpstreamProxyConfig{
		ID:       testUpstreamProxyID,
		Endpoint: testUpstreamProxyEndpoint,
		Auth:     UpstreamProxyAuthConfig{Type: upstreamProxyAuthNone},
		Defaults: UpstreamProxyDefaults{Country: "AU", Region: testUpstreamProxyRegion, IPType: testUpstreamProxyIPType},
	}
	tests := map[string]UpstreamProxyCapabilities{
		"country": {Countries: []string{"NZ"}, Regions: []string{testUpstreamProxyRegion}, IPTypes: []string{testUpstreamProxyIPType}},
		"region":  {Countries: []string{"AU"}, Regions: []string{"vic"}, IPTypes: []string{testUpstreamProxyIPType}},
		"ip type": {Countries: []string{"AU"}, Regions: []string{testUpstreamProxyRegion}, IPTypes: []string{"datacenter"}},
	}

	for name, capabilities := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{profile}, capabilities)
			if err == nil {
				t.Fatal("ResolveUpstreamProxyProfiles() error = nil, want capability contradiction")
			}
		})
	}
}

func TestResolveUpstreamProxyProfilesRejectsInvalidCredentialsAndTemplates(t *testing.T) {
	const missingEnvironment = "TEST_PROXY_ENVIRONMENT_THAT_MUST_NOT_EXIST"
	previous, existed := os.LookupEnv(missingEnvironment)
	err := os.Unsetenv(missingEnvironment)
	if err != nil {
		t.Fatalf("Unsetenv: %v", err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(missingEnvironment, previous)
		}
	})

	tests := map[string]struct {
		usernameEnv string
		username    string
		passwordEnv string
		password    string
		template    string
	}{
		"missing-environment":        {usernameEnv: missingEnvironment, template: upstreamProxyDefaultUsernameTemplate},
		"invalid-environment-name":   {usernameEnv: "9INVALID", template: upstreamProxyDefaultUsernameTemplate},
		"empty-username-environment": {template: upstreamProxyDefaultUsernameTemplate},
		"invalid-password-environment-name": {
			username: testUpstreamProxyUsername, passwordEnv: "BAD-NAME", template: upstreamProxyDefaultUsernameTemplate,
		},
		"missing-password-environment": {
			username: testUpstreamProxyUsername, passwordEnv: missingEnvironment, template: upstreamProxyDefaultUsernameTemplate,
		},
		"invalid-template":     {username: testUpstreamProxyUsername, template: "{{"},
		"unsupported-function": {username: testUpstreamProxyUsername, template: "{{printf \"%s\" .Username}}"},
		"oversized-template":   {username: testUpstreamProxyUsername, template: strings.Repeat("x", strawpb.MaxUpstreamProxyUsernameTemplateBytes+1)},
		"username-control":     {username: "account\r\nleak", template: upstreamProxyDefaultUsernameTemplate},
		"password-control":     {username: testUpstreamProxyUsername, password: "secret\r\nleak", template: upstreamProxyDefaultUsernameTemplate},
		"template-nul":         {username: testUpstreamProxyUsername, template: upstreamProxyDefaultUsernameTemplate + "\x00"},
		"username-colon":       {username: "account:zone", template: upstreamProxyDefaultUsernameTemplate},
		"rendered-colon":       {username: testUpstreamProxyUsername, template: upstreamProxyDefaultUsernameTemplate + ":zone"},
		"rendered-oversize":    {username: strings.Repeat("x", strawpb.MaxUpstreamProxyRenderedCredentialBytes+1), template: upstreamProxyDefaultUsernameTemplate},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			usernameEnv := test.usernameEnv
			if usernameEnv == "" {
				usernameEnv = "TEST_PROXY_INVALID_USERNAME"
				t.Setenv(usernameEnv, test.username)
			}
			passwordEnv := test.passwordEnv
			if test.password != "" {
				passwordEnv = "TEST_PROXY_INVALID_PASSWORD"
				t.Setenv(passwordEnv, test.password)
			}

			_, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{
				ID:       testUpstreamProxyID,
				Endpoint: testUpstreamProxyEndpoint,
				Auth: UpstreamProxyAuthConfig{
					Type:             upstreamProxyAuthBasic,
					UsernameEnv:      usernameEnv,
					PasswordEnv:      passwordEnv,
					UsernameTemplate: test.template,
				},
			}}, UpstreamProxyCapabilities{})
			if err == nil {
				t.Fatal("ResolveUpstreamProxyProfiles() error = nil, want rejection")
			}
			if strings.Contains(err.Error(), test.username) && test.username != "" {
				t.Fatalf("error leaked username value: %v", err)
			}
			if strings.Contains(err.Error(), test.password) && test.password != "" {
				t.Fatalf("error leaked password value: %v", err)
			}
		})
	}
}

func TestUpstreamProxyConnectorSendsCONNECTAndPreservesBufferedBytes(t *testing.T) {
	endpoint, requests, closeProxy := startStaticResponseProxy(t, "HTTP/1.1 200 Connection Established\r\nContent-Length: 0\r\n\r\nhello")
	defer closeProxy()
	profiles := resolveTestProfiles(t, endpoint, true)
	connector := newUpstreamProxyConnector(profiles, (&net.Dialer{}).DialContext, nil)
	instruction := testProxyInstruction()

	conn, failure := connector.Open(context.Background(), instruction, "destination.test", 8443)
	if failure != nil {
		t.Fatalf("Open() failure = %v", failure)
	}
	defer func() { _ = conn.Close() }()

	request := <-requests
	wantAuthorization := "Basic " + base64.StdEncoding.EncodeToString([]byte("account-country-au-session-0123456789abcdef0123456789abcdef:secret"))
	if request.authority != "destination.test:8443" || request.host != request.authority || request.authorization != wantAuthorization {
		t.Fatalf("CONNECT request = %+v, want authority/Host/auth for destination.test:8443", request)
	}

	buffer := make([]byte, 5)
	_, err := io.ReadFull(conn, buffer)
	if err != nil {
		t.Fatalf("read buffered tunnel bytes: %v", err)
	}
	if string(buffer) != "hello" {
		t.Fatalf("buffered bytes = %q, want hello", buffer)
	}
}

func TestUpstreamProxyConnectorMapsResponses(t *testing.T) {
	oversized := "HTTP/1.1 200 OK\r\nX-Oversized: " + strings.Repeat("x", upstreamProxyResponseHeaderBytes) + "\r\n\r\n"
	tests := map[string]struct {
		response string
		fact     string
		status   uint32
	}{
		"authentication": {response: "HTTP/1.1 407 Proxy Authentication Required\r\n\r\n", fact: upstreamProxyAuthenticationFact, status: 407},
		"rejected":       {response: "HTTP/1.1 502 Bad Gateway\r\n\r\n", fact: upstreamProxyConnectRejectedFact, status: 502},
		"status-line":    {response: "HTTP/1.1 two Bad\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"bare-lf":        {response: "HTTP/1.1 200 OK\n\n", fact: upstreamProxyProtocolErrorFact},
		"folded":         {response: "HTTP/1.1 200 OK\r\nX-Test: value\r\n folded\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"body":           {response: "HTTP/1.1 200 OK\r\nContent-Length: 1\r\n\r\nx", fact: upstreamProxyProtocolErrorFact},
		"transfer":       {response: "HTTP/1.1 200 OK\r\nTransfer-Encoding: chunked\r\n\r\n", fact: upstreamProxyProtocolErrorFact},
		"oversized":      {response: oversized, fact: upstreamProxyProtocolErrorFact},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			endpoint, _, closeProxy := startStaticResponseProxy(t, test.response)
			defer closeProxy()
			connector := newUpstreamProxyConnector(resolveTestProfiles(t, endpoint, false), (&net.Dialer{}).DialContext, nil)

			conn, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
			if conn != nil {
				_ = conn.Close()
				t.Fatal("Open() returned a connection for a rejected response")
			}
			if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != test.fact {
				t.Fatalf("Open() failure = %#v, want upstream_proxy_failure/%s", failure, test.fact)
			}
			if test.status == 0 && failure.upstreamStatus != nil {
				t.Fatalf("upstream status = %v, want absent", *failure.upstreamStatus)
			}
			if test.status != 0 && (failure.upstreamStatus == nil || *failure.upstreamStatus != test.status) {
				t.Fatalf("upstream status = %v, want %d", failure.upstreamStatus, test.status)
			}
		})
	}
}

func TestUpstreamProxyConnectorCancellationClosesSocket(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer func() { _ = listener.Close() }()
	requestRead := make(chan struct{})
	socketClosed := make(chan struct{})
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		close(requestRead)
		_, _ = reader.ReadByte()
		close(socketClosed)
	}()

	profiles := resolveTestProfiles(t, "http://"+listener.Addr().String(), false)
	connector := newUpstreamProxyConnector(profiles, (&net.Dialer{}).DialContext, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan *executionError, 1)
	go func() {
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		done <- failure
	}()
	select {
	case <-requestRead:
	case <-time.After(time.Second):
		t.Fatal("proxy did not receive CONNECT request")
	}
	cancel()

	select {
	case failure := <-done:
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_CANCELLED {
			t.Fatalf("cancellation failure = %#v, want cancelled", failure)
		}
	case <-time.After(time.Second):
		t.Fatal("connector did not return after cancellation")
	}
	select {
	case <-socketClosed:
	case <-time.After(time.Second):
		t.Fatal("connector cancellation did not close proxy socket")
	}
}

func TestUpstreamProxyConnectorMapsDeadlineAndDialFailure(t *testing.T) {
	t.Run("deadline", func(t *testing.T) {
		client, server := net.Pipe()
		defer func() { _ = server.Close() }()
		requestRead := make(chan struct{})
		go func() {
			request, err := http.ReadRequest(bufio.NewReader(server))
			if err == nil {
				_ = request.Body.Close()
				close(requestRead)
			}
		}()

		connector := newUpstreamProxyConnector(resolveTestProfiles(t, testUpstreamProxyEndpoint, false), func(context.Context, string, string) (net.Conn, error) {
			return client, nil
		}, nil)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		_, failure := connector.Open(ctx, testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED || failure.timeoutType != strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT {
			t.Fatalf("deadline failure = %#v, want total timeout", failure)
		}
		select {
		case <-requestRead:
		default:
			t.Fatal("proxy did not receive CONNECT before deadline")
		}
	})

	t.Run("dial", func(t *testing.T) {
		var address string
		connector := newUpstreamProxyConnector(resolveTestProfiles(t, "http://configured.proxy:3128", false), func(_ context.Context, _, got string) (net.Conn, error) {
			address = got

			return nil, errors.New("dial failed")
		}, nil)
		_, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
		if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != upstreamProxyConnectFailedFact {
			t.Fatalf("dial failure = %#v, want upstream proxy connect failure", failure)
		}
		if address != "configured.proxy:3128" {
			t.Fatalf("dial address = %q, want configured endpoint only", address)
		}
	})
}

func TestUpstreamProxyConnectorUsesStrictOuterTLS(t *testing.T) {
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	proxy.StartTLS()
	defer proxy.Close()

	connector := newUpstreamProxyConnector(resolveTestProfiles(t, proxy.URL, false), (&net.Dialer{}).DialContext, nil)
	_, failure := connector.Open(context.Background(), testProxyInstruction(), "destination.test", 443)
	if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_UPSTREAM_PROXY_FAILURE || failure.fact != upstreamProxyTLSFailedFact {
		t.Fatalf("Open() failure = %#v, want strict outer TLS failure", failure)
	}
}

type countingResolver struct {
	lookups atomic.Int32
}

func (r *countingResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target must not be resolved locally")
}

func (r *countingResolver) LookupCNAME(context.Context, string) ([]string, error) {
	r.lookups.Add(1)

	return nil, errors.New("remote target CNAME must not be resolved locally")
}

type connectRequestObservation struct {
	authority     string
	host          string
	authorization string
}

func startStaticResponseProxy(t *testing.T, response string) (string, <-chan connectRequestObservation, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	requests := make(chan connectRequestObservation, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		request, readErr := http.ReadRequest(bufio.NewReader(conn))
		if readErr != nil {
			return
		}
		requests <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		_, _ = io.WriteString(conn, response)
	}()

	return "http://" + listener.Addr().String(), requests, func() { _ = listener.Close() }
}

func startForwardingConnectProxy(t *testing.T, destination string, useTLS bool) (*httptest.Server, chan connectRequestObservation) {
	t.Helper()
	observations := make(chan connectRequestObservation, 16)
	proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		observations <- connectRequestObservation{authority: request.RequestURI, host: request.Host, authorization: request.Header.Get("Proxy-Authorization")}
		upstream, err := (&net.Dialer{}).DialContext(request.Context(), "tcp", destination)
		if err != nil {
			http.Error(w, "connect failed", http.StatusBadGateway)

			return
		}
		hijacker, ok := w.(http.Hijacker)
		if !ok {
			_ = upstream.Close()
			http.Error(w, "hijacking unavailable", http.StatusInternalServerError)

			return
		}
		client, buffered, err := hijacker.Hijack()
		if err != nil {
			_ = upstream.Close()

			return
		}

		_, err = buffered.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n")
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}

		err = buffered.Flush()
		if err != nil {
			_ = client.Close()
			_ = upstream.Close()

			return
		}
		go func() {
			_, _ = io.Copy(upstream, client)
			_ = upstream.Close()
		}()
		_, _ = io.Copy(client, upstream)
		_ = client.Close()
	}))
	proxy.Config.ErrorLog = log.New(io.Discard, "", 0)
	if useTLS {
		proxy.StartTLS()
	} else {
		proxy.Start()
	}

	return proxy, observations
}

func startEchoServer(t *testing.T) (string, func()) {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		_, _ = io.Copy(conn, conn)
	}()

	return listener.Addr().String(), func() { _ = listener.Close() }
}

func resolveTestProfiles(t *testing.T, endpoint string, basic bool) map[string]UpstreamProxyProfile {
	t.Helper()
	auth := UpstreamProxyAuthConfig{Type: upstreamProxyAuthNone}
	if basic {
		t.Setenv("TEST_CONNECT_PROXY_USERNAME", testUpstreamProxyUsername)
		t.Setenv("TEST_CONNECT_PROXY_PASSWORD", "secret")
		auth = UpstreamProxyAuthConfig{
			Type:             upstreamProxyAuthBasic,
			UsernameEnv:      "TEST_CONNECT_PROXY_USERNAME",
			PasswordEnv:      "TEST_CONNECT_PROXY_PASSWORD",
			UsernameTemplate: "{{.Username}}-country-{{lower .Country}}-session-{{.Session}}",
		}
	}
	profiles, err := ResolveUpstreamProxyProfiles([]UpstreamProxyConfig{{ID: testUpstreamProxyID, Endpoint: endpoint, Auth: auth}}, UpstreamProxyCapabilities{})
	if err != nil {
		t.Fatalf("ResolveUpstreamProxyProfiles() error = %v", err)
	}

	return profiles
}

func newProxyExecutor(t *testing.T, endpoint string, resolver Resolver, additional ExecutorOptions) *Executor {
	t.Helper()
	additional.Resolver = resolver
	additional.UpstreamProxyProfiles = resolveTestProfiles(t, endpoint, true)
	additional.UpstreamProxyPools = map[string]string{testUpstreamProxyPool: testUpstreamProxyID}

	return NewExecutor(additional)
}

func remoteRequestStart(rawURL string) *strawpb.RequestStart {
	start := requestStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remoteTunnelStart(rawURL string) *strawpb.RequestStart {
	start := tunnelStart(rawURL, remotePolicy())
	start.SelectedPoolId = testUpstreamProxyPool
	start.UpstreamProxy = testProxyInstruction()

	return start
}

func remotePolicy() *strawpb.DestinationPolicy {
	return &strawpb.DestinationPolicy{
		RedirectPolicy: strawpb.RedirectPolicy_REDIRECT_POLICY_UNSPECIFIED,
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_UPSTREAM_PROXY_REMOTE,
	}
}

func testProxyInstruction() *strawpb.UpstreamProxyInstruction {
	return &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId:   testUpstreamProxyID,
		ProviderSessionId: testUpstreamProxySession,
		Country:           "AU",
		Region:            testUpstreamProxyRegion,
		IpType:            testUpstreamProxyIPType,
	}
}

func authorityFromURL(t *testing.T, rawURL string) string {
	t.Helper()
	target, failure := parseTarget(&strawpb.RequestStart{Url: rawURL})
	if failure != nil {
		t.Fatalf("parseTarget() failure = %v", failure)
	}

	return net.JoinHostPort(target.host, strconv.FormatUint(uint64(target.port), 10))
}

func responseHeaderValue(response *strawpb.ResponseStart, name string) string {
	for _, header := range response.GetHeaders() {
		if header.GetName() == name {
			return string(header.GetValue())
		}
	}

	return ""
}

func portFromAddress(t *testing.T, address string) string {
	t.Helper()
	_, port, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("SplitHostPort(%q): %v", address, err)
	}

	return port
}
