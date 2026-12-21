package egress

import (
	"context"
	_ "embed"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"sort"
	"testing"

	"golang.org/x/net/http2"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	"github.com/beremaran/straw/server/internal/egress/testsupport/wiretest"
)

func newConformanceObserver(t *testing.T) *wiretest.Observer {
	return newConformanceObserverConnections(t, 1)
}

func newConformanceObserverConnections(t *testing.T, connections int) *wiretest.Observer {
	return wiretest.NewObserver(t, connections, []string{http2.NextProtoTLS, profileHTTP11})
}

func runProfileObservation(t *testing.T, fingerprint string) observedConformance {
	t.Helper()

	observer := newConformanceObserver(t)
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{profileObserverHost: netip.MustParseAddr("127.0.0.1")},
		insecureSkipVerify: true,
	})

	return executeProfileObservation(t, exec, observer, fingerprint)
}

func mustObserverPort(t *testing.T, observer *wiretest.Observer) int {
	t.Helper()

	port, err := observer.Port()
	if err != nil {
		t.Fatalf("observer.Port() error = %v", err)
	}

	return port
}

func executeProfileObservation(t *testing.T, exec *Executor, observer *wiretest.Observer, fingerprint string) observedConformance {
	t.Helper()

	start := requestStart(
		fmt.Sprintf("https://%s:%d/", profileObserverHost, mustObserverPort(t, observer)),
		directPolicy(true),
	)
	start.Method = http.MethodGet
	start.Headers = []*strawpb.Header{
		{Name: "user-agent", Value: []byte("profile-conformance")},
		{Name: "accept", Value: []byte("*/*")},
	}
	start.InjectionOperations = nil
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: fingerprint}

	frames := exec.Execute(context.Background(), start, nil, 1, nil)
	errFrame := terminalErrorOrNil(frames)
	if errFrame != nil {
		observation := observer.Wait(t)
		t.Fatalf("%q profile request error = %#v; observer = %+v", fingerprint, errFrame, observation)
	}

	return observer.Wait(t)
}

func sortedStrings(values []string) []string {
	clone := slices.Clone(values)
	sort.Strings(clone)

	return clone
}
