package egress

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestWorkerShutdownClosesExecutorPool(t *testing.T) {
	t.Parallel()

	var closedConns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closedConns.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, unitTestHost)
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{unitTestHost: loopbackIP(t, server.URL)},
		Pool: UpstreamConnectionPoolOptions{
			Enabled:             true,
			MaxIdleConnsPerHost: 2,
			IdleTimeout:         time.Second,
			MaxLifetime:         time.Minute,
		},
	})

	frames := exec.ExecuteWithDeployment(context.Background(), testTenantA, requestStart(target, directPolicy(true)), nil, 1, nil)
	if terminalErrorOrNil(frames) != nil {
		t.Fatalf("ExecuteWithDeployment() frames = %#v, want success", frames)
	}

	exec.CloseIdleConnections()

	deadline := time.Now().Add(time.Second)
	for closedConns.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if closedConns.Load() == 0 {
		t.Fatal("shutdown cleanup did not close pooled idle connection")
	}
}

func TestExecutorBaselineUsesExistingRetryAndPoolBoundaries(t *testing.T) {
	t.Parallel()

	resolver := hostResolver{unitTestHost: netip.MustParseAddr("203.0.113.10")}
	exec := NewExecutor(ExecutorOptions{Resolver: resolver, Pool: UpstreamConnectionPoolOptions{Enabled: true}})
	base := requestStart("http://unit.test:8080", &strawpb.DestinationPolicy{
		AllowedCidrs:   []string{"203.0.113.0/24"},
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_MODE_DIRECT_LOCAL,
	})
	target, failure := parseTarget(base)
	if failure != nil {
		t.Fatalf("parseTarget() failure = %v", failure)
	}
	emptyKey, failure := exec.poolKey(context.Background(), testTenantA, target, base)
	if failure != nil {
		t.Fatalf("empty baseline poolKey() failure = %v", failure)
	}
	defaultAlias := proto.Clone(base).(*strawpb.RequestStart)
	defaultAlias.FingerprintInstruction = nil
	defaultKey, failure := exec.poolKey(context.Background(), testTenantA, target, defaultAlias)
	if failure != nil {
		t.Fatalf("default baseline poolKey() failure = %v", failure)
	}
	if emptyKey != defaultKey {
		t.Fatalf("baseline aliases split pool key: empty=%+v default=%+v", emptyKey, defaultKey)
	}
	named := proto.Clone(base).(*strawpb.RequestStart)
	named.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}
	namedKey, failure := exec.poolKey(context.Background(), testTenantA, target, named)
	if failure != nil {
		t.Fatalf("named poolKey() failure = %v", failure)
	}
	if namedKey == emptyKey {
		t.Fatal("named and baseline requests share a pool key")
	}
}
