package egress

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestTunnelAdapterSetsTimeoutTypeField(t *testing.T) {
	t.Parallel()

	executor := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"timeout.test": netip.MustParseAddr("127.0.0.1")},
		DialContext: func(context.Context, string, string) (net.Conn, error) {
			return nil, context.DeadlineExceeded
		},
	})
	start := tunnelStart("connect://timeout.test:443", directPolicy(true))

	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	_, _, errFrame := (tunnelAdapter{executor: executor}).OpenTunnel(ctx, start)
	if got := errFrame.GetTimeoutType(); got != strawpb.TimeoutType_TIMEOUT_TYPE_TOTAL_DEADLINE_TIMEOUT {
		t.Fatalf("timeout type = %v, want total deadline", got)
	}
	if _, exists := errFrame.GetDetails()["timeout_type"]; exists {
		t.Fatal("timeout_type is duplicated in error details")
	}
}
