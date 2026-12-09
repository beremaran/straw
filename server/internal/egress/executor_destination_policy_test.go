package egress

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestExecutorOpenTunnelUsesDestinationPolicyDial(t *testing.T) {
	t.Parallel()

	client, server := net.Pipe()
	defer func() { _ = client.Close() }()
	defer func() { _ = server.Close() }()

	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"tunnel.test": netip.MustParseAddr("203.0.113.10")},
		DialContext: func(_ context.Context, _, address string) (net.Conn, error) {
			if address != "203.0.113.10:443" {
				t.Fatalf("dial address = %q, want 203.0.113.10:443", address)
			}

			return client, nil
		},
	})

	conn, target, _, failure := exec.openTunnel(context.Background(), tunnelStart("connect://tunnel.test:443", &strawpb.DestinationPolicy{
		AllowedCidrs:   []string{"203.0.113.10/32"},
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
	}))
	if failure != nil {
		t.Fatalf("openTunnel() failure = %v", failure)
	}
	defer func() { _ = conn.Close() }()

	if target.host != "tunnel.test" || target.port != 443 {
		t.Fatalf("target = %+v, want tunnel.test:443", target)
	}
}

func TestExecutorOpenTunnelAppliesDeniedIPPolicy(t *testing.T) {
	t.Parallel()

	exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"blocked.test": netip.MustParseAddr("127.0.0.1")}})

	conn, _, _, failure := exec.openTunnel(context.Background(), tunnelStart("connect://blocked.test:443", directPolicy(false)))
	if conn != nil {
		_ = conn.Close()
		t.Fatal("openTunnel() connection is non-nil for denied destination")
	}

	if failure == nil || failure.code != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("openTunnel() failure = %v, want destination denied", failure)
	}
}

func TestExecutorRejectsResolvedDeniedIPAndRedactsDetails(t *testing.T) {
	t.Parallel()

	dialed := false
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"metadata.test": netip.MustParseAddr("169.254.169.254")},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			dialed = true

			return nil, errors.New("unexpected dial")
		},
	})
	start := requestStart("http://metadata.test/secret?token=abc", directPolicy(false))
	start.Headers = []*strawpb.Header{{Name: "Authorization", Value: []byte("secret")}}

	frames := exec.Execute(context.Background(), start, nil, 1, nil)

	if dialed {
		t.Fatal("executor dialed a denied destination")
	}
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
	if got := errFrame.GetFact(); got != "dns_denied_ip" {
		t.Fatalf("fact = %q, want dns_denied_ip", got)
	}
}

func TestExecutorDeniesPrivateAndMetadataIPsByDefault(t *testing.T) {
	t.Parallel()

	tests := map[string]netip.Addr{
		"private":  netip.MustParseAddr("10.0.0.1"),
		"metadata": netip.MustParseAddr("100.100.100.200"),
	}
	for name, addr := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			exec := NewExecutor(ExecutorOptions{Resolver: staticResolver{"denied.test": addr}})
			frames := exec.Execute(context.Background(), requestStart("http://denied.test", directPolicy(false)), nil, 1, nil)
			if got := terminalError(t, frames).GetCode(); got != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
				t.Fatalf("code = %v, want destination_denied", got)
			}
		})
	}
}

func TestExecutorAllowedCIDRsOverridePrivateAndMetadataDenials(t *testing.T) {
	t.Parallel()

	tests := map[string]netip.Addr{
		"private":  netip.MustParseAddr("10.0.0.1"),
		"loopback": netip.MustParseAddr("127.0.0.1"),
		"metadata": netip.MustParseAddr("169.254.169.254"),
	}
	for name, addr := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			policy := directPolicy(false)
			policy.AllowedCidrs = []string{addr.String() + "/32"}

			dialed := false
			exec := NewExecutor(ExecutorOptions{
				Resolver: staticResolver{"override.test": addr},
				DialContext: func(context.Context, string, string) (net.Conn, error) {
					dialed = true

					return nil, errors.New("no real upstream in this test")
				},
			})

			frames := exec.Execute(context.Background(), requestStart("http://override.test", policy), nil, 1, nil)
			if !dialed {
				t.Fatal("executor did not dial the allowed_cidrs-overridden address")
			}
			errFrame := terminalError(t, frames)
			if errFrame.GetFact() == dnsDeniedIPFact {
				t.Fatalf("details = %#v, want no destination-denied rejection", errFrame.GetDetails())
			}
		})
	}
}

func TestExecutorIs4In6NeverOverriddenByAllowedCIDRs(t *testing.T) {
	t.Parallel()

	addr := netip.MustParseAddr("::ffff:169.254.169.254")
	policy := directPolicy(false)
	policy.AllowedCidrs = []string{"::ffff:0:0/96"}

	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"mapped.test": addr},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			t.Fatal("executor dialed an Is4In6 address")

			return nil, errors.New("unexpected dial")
		},
	})

	frames := exec.Execute(context.Background(), requestStart("http://mapped.test", policy), nil, 1, nil)
	errFrame := terminalError(t, frames)
	if errFrame.GetCode() != strawpb.ErrorCode_ERROR_CODE_DESTINATION_DENIED {
		t.Fatalf("code = %v, want destination_denied", errFrame.GetCode())
	}
}
