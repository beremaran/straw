package egress

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"sync/atomic"
	"testing"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
)

type multiIPResolver struct {
	ips []netip.Addr
}

func (r multiIPResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	out := make([]net.IPAddr, 0, len(r.ips))
	for _, ip := range r.ips {
		out = append(out, net.IPAddr{IP: net.ParseIP(ip.String())})
	}

	return out, nil
}

func (r multiIPResolver) LookupCNAME(_ context.Context, host string) ([]string, error) {
	return []string{host}, nil
}

func TestProfiledRequestFallsBackToNextValidatedAddressOnDialFailure(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("fallback"))
	}))
	t.Cleanup(server.Close)

	var dials atomic.Int32
	exec := NewExecutor(ExecutorOptions{
		Resolver: multiIPResolver{ips: []netip.Addr{
			netip.MustParseAddr("127.0.0.2"),
			loopbackIP(t, server.URL),
		}},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			dials.Add(1)
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			if host == "127.0.0.2" {
				return nil, errors.New("simulated dial failure")
			}

			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
	})
	start := requestStart(rewriteHost(t, server.URL, "fallback.profile.test"), directPolicy(true))
	start.Method = http.MethodGet
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	frames := exec.Execute(context.Background(), start, nil, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("profiled fallback request error = %#v", errFrame)
	}
	if got := frames[1].GetResponseStart().GetStatus(); got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if dials.Load() != 2 {
		t.Fatalf("dial attempts = %d, want 2 (first address failed, second used)", dials.Load())
	}
}

func TestProfiledRequestsOpenOneConnectionPerRequest(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	t.Cleanup(server.Close)

	var dials atomic.Int32
	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"nopools.profile.test": loopbackIP(t, server.URL)},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			dials.Add(1)

			return (&net.Dialer{}).DialContext(ctx, network, address)
		},
	})
	start := requestStart(rewriteHost(t, server.URL, "nopools.profile.test"), directPolicy(true))
	start.Method = http.MethodGet
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	for range 2 {
		frames := exec.Execute(context.Background(), start, nil, 1, nil)
		if errFrame := terminalErrorOrNil(frames); errFrame != nil {
			t.Fatalf("profiled request error = %#v", errFrame)
		}
	}
	if dials.Load() != 2 {
		t.Fatalf("dial attempts = %d, want 2 (one connection per request)", dials.Load())
	}
}

func TestProfiledHTTP1StreamsLargeBodyWithoutChunkedEncoding(t *testing.T) {
	t.Parallel()

	body := bytes.Repeat([]byte("y"), 100<<10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, err := io.ReadAll(r.Body)
		if err != nil || !bytes.Equal(got, body) || r.ContentLength != int64(len(body)) || len(r.TransferEncoding) != 0 {
			http.Error(w, "body mismatch", http.StatusBadRequest)

			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	exec := NewExecutor(ExecutorOptions{
		Resolver: staticResolver{"streamhttp1.profile.test": loopbackIP(t, server.URL)},
	})
	start := requestStart(rewriteHost(t, server.URL, "streamhttp1.profile.test"), directPolicy(true))
	start.Method = http.MethodPost
	start.FingerprintInstruction = &strawpb.FingerprintInstruction{ProfileName: chrome120FingerprintProfile}

	frames := exec.Execute(context.Background(), start, body, 1, nil)
	if errFrame := terminalErrorOrNil(frames); errFrame != nil {
		t.Fatalf("profiled HTTP/1.1 upload error = %#v", errFrame)
	}
	if got := frames[1].GetResponseStart().GetStatus(); got != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", got, http.StatusNoContent)
	}
}
