package egress

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorRejectsDeniedHostSuffix(t *testing.T) {
	t.Parallel()

	policy := directPolicy(true)
	policy.DeniedHostSuffixes = []string{"blocked.example"}

	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"sub.blocked.example": netip.MustParseAddr("127.0.0.1")},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			t.Fatal("executor dialed a denied-host-suffix target")

			return nil, errors.New("unexpected dial")
		},
	})

	frames := exec.Execute(context.Background(), requestStart("http://sub.blocked.example", policy), nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
	if got := errFrame.GetFact(); got != "host_denied_suffix" {
		t.Fatalf("fact = %q, want host_denied_suffix", got)
	}
}

func TestExecutorRejectsDeniedCNAMESuffix(t *testing.T) {
	t.Parallel()

	policy := directPolicy(true)
	policy.DeniedCnameSuffixes = []string{"denied-cdn.example"}

	exec := NewExecutor(ExecutorOptions{
		Resolver: cnameResolver{
			staticResolver: staticResolver{"cname.test": netip.MustParseAddr("127.0.0.1")},
			cnames:         []string{"edge.denied-cdn.example."},
		},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			t.Fatal("executor dialed a denied-cname-suffix target")

			return nil, errors.New("unexpected dial")
		},
	})

	frames := exec.Execute(context.Background(), requestStart("http://cname.test", policy), nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
	if got := errFrame.GetFact(); got != "cname_denied_suffix" {
		t.Fatalf("fact = %q, want cname_denied_suffix", got)
	}
}

func TestExecutorRejectsDeniedCNAMESuffixWhenLookupFails(t *testing.T) {
	t.Parallel()

	policy := directPolicy(true)
	policy.DeniedCnameSuffixes = []string{"denied-cdn.example"}

	exec := NewExecutor(ExecutorOptions{
		Resolver: errorCNAMEResolver{
			staticResolver: staticResolver{"cname-lookup-failure.test": netip.MustParseAddr("127.0.0.1")},
		},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			t.Fatal("executor dialed a target after its CNAME lookup failed")

			return nil, errors.New("unexpected dial")
		},
	})

	frames := exec.Execute(context.Background(), requestStart("http://cname-lookup-failure.test", policy), nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
	if got := errFrame.GetFact(); got != "cname_lookup_failed" {
		t.Fatalf("fact = %q, want cname_lookup_failed", got)
	}
}

func TestExecutorRejectsDeniedCNAMESuffixIntermediate(t *testing.T) {
	t.Parallel()

	policy := directPolicy(true)
	policy.DeniedCnameSuffixes = []string{"denied-intermediate.example"}

	exec := NewExecutor(ExecutorOptions{
		Resolver: cnameResolver{
			staticResolver: staticResolver{"cname.test": netip.MustParseAddr("127.0.0.1")},
			cnames:         []string{"hop1.denied-intermediate.example.", "clean-target.example."},
		},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			t.Fatal("executor dialed a denied-cname-suffix target")

			return nil, errors.New("unexpected dial")
		},
	})

	frames := exec.Execute(context.Background(), requestStart("http://cname.test", policy), nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
	if got := errFrame.GetFact(); got != "cname_denied_suffix" {
		t.Fatalf("fact = %q, want cname_denied_suffix", got)
	}
}

func TestExecutorBlocksDNSRebindingByDialingValidatedIP(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	var dialAddress string
	dialer := &net.Dialer{}
	target := rewriteHost(t, server.URL, "rebind.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"rebind.test": loopbackIP(t, server.URL)},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			dialAddress = address

			return dialer.DialContext(ctx, network, address)
		},
	})

	frames := exec.Execute(context.Background(), requestStart(target, directPolicy(true)), nil, 1, nil)

	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("unexpected error frame: %#v", terminalErrorOrNil(frames))
	}
	host, _, err := net.SplitHostPort(dialAddress)
	if err != nil {
		t.Fatalf("dial address %q: %v", dialAddress, err)
	}
	if host != loopbackIP(t, server.URL).String() {
		t.Fatalf("dial host = %q, want validated IP %q", host, loopbackIP(t, server.URL))
	}
}
