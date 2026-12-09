package egress

import (
	"context"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestProfilePinnedDialPreservesOriginalHostAndCertificate(t *testing.T) {
	t.Parallel()

	var seenHost, seenSNI string
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenHost = r.Host
		if r.TLS != nil {
			seenSNI = r.TLS.ServerName
		}
		_, _ = w.Write([]byte("profiled"))
	}))
	server.StartTLS()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "example.com")
	wantURL, err := url.Parse(target)
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}

	var dialAddress string
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"example.com": loopbackIP(t, server.URL)},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialAddress = address

			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
		RootCAs: func() *x509.CertPool {
			pool := x509.NewCertPool()
			pool.AddCert(server.Certificate())

			return pool
		}(),
	})
	start := requestStart(target, directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	frames := exec.Execute(context.Background(), start, nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("profiled request error = %#v", errFrame)
	}

	dialHost, _, err := net.SplitHostPort(dialAddress)
	if err != nil {
		t.Fatalf("split dial address %q: %v", dialAddress, err)
	}
	if dialHost != loopbackIP(t, server.URL).String() {
		t.Fatalf("dial host = %q, want validated IP %q", dialHost, loopbackIP(t, server.URL))
	}
	if seenHost != wantURL.Host {
		t.Fatalf("upstream Host = %q, want original URL host %q", seenHost, wantURL.Host)
	}
	if seenSNI != "example.com" {
		t.Fatalf("upstream SNI = %q, want example.com", seenSNI)
	}
}

func TestProfileCancellationStopsPinnedDial(t *testing.T) {
	t.Parallel()

	dialStarted := make(chan struct{})
	var startedOnce sync.Once
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"cancel.profile.test": netip.MustParseAddr("127.0.0.1")},
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			startedOnce.Do(func() { close(dialStarted) })
			<-ctx.Done()

			return nil, ctx.Err()
		},
	})
	start := requestStart("http://cancel.profile.test/", directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan []*strawpb.StreamFrame, 1)
	go func() { done <- exec.Execute(ctx, start, nil, 1, nil) }()

	select {
	case <-dialStarted:
	case <-time.After(time.Second):
		t.Fatal("profiled dialer did not start")
	}
	cancel()

	select {
	case frames := <-done:
		if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_CANCELLED {
			t.Fatalf("error code = %v, want cancelled", got)
		}
	case <-time.After(time.Second):
		t.Fatal("profiled cancellation did not stop the dial")
	}
}

func TestProfileDeadlineDuringPinnedDial(t *testing.T) {
	t.Parallel()

	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"deadline.profile.test": netip.MustParseAddr("127.0.0.1")},
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		},
	})
	start := requestStart("http://deadline.profile.test/", directPolicy(true))
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(20*time.Millisecond))
	defer cancel()
	frames := exec.Execute(ctx, start, nil, 1, nil)
	if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_TIMEOUT_EXCEEDED {
		t.Fatalf("error code = %v, want timeout_exceeded", got)
	}
}

type profileOrderResolver struct {
	addr    netip.Addr
	lookups atomic.Int32
}

func (r *profileOrderResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	r.lookups.Add(1)

	return []net.IPAddr{{IP: net.ParseIP(r.addr.String())}}, nil
}

func (r *profileOrderResolver) LookupCNAME(_ context.Context, host string) ([]string, error) {
	return []string{host}, nil
}
