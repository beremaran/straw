package egress

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func TestProfileConnectionIsolationDoesNotFollowRedirects(t *testing.T) {
	t.Parallel()

	var newConnections atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "/final", http.StatusFound)

			return
		}
		_, _ = w.Write([]byte("ok"))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			newConnections.Add(1)
		}
	}
	server.StartTLS()
	t.Cleanup(server.Close)

	target := rewriteHost(t, server.URL, "reuse.profile.test")
	exec := NewExecutor(ExecutorOptions{
		Resolver:           staticResolver{"reuse.profile.test": loopbackIP(t, server.URL)},
		insecureSkipVerify: true,
	})

	redirectURL, err := url.Parse(target)
	if err != nil {
		t.Fatalf("parse target: %v", err)
	}
	redirectURL.Path = "/redirect"
	redirect := requestStart(redirectURL.String(), directPolicy(true))
	redirect.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}
	redirectFrames := exec.Execute(context.Background(), redirect, nil, 1, nil)
	if errFrame := terminalErrorOrNil(redirectFrames); errFrame != nil {
		t.Fatalf("redirect request error = %#v", errFrame)
	}
	if got := redirectFrames[1].GetResponseStart().GetStatus(); got != http.StatusFound {
		t.Fatalf("redirect status = %d, want %d", got, http.StatusFound)
	}

	for range 2 {
		start := requestStart(target, directPolicy(true))
		start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}
		frames := exec.Execute(context.Background(), start, nil, 1, nil)
		if errFrame := terminalErrorOrNil(frames); errFrame != nil {
			t.Fatalf("profiled request error = %#v", errFrame)
		}
	}
	if got := newConnections.Load(); got != 3 {
		t.Fatalf("new connections = %d, want 3 request-scoped connections", got)
	}
}
