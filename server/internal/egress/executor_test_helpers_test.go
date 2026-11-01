package egress

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

const xProtoHeader = "X-Proto"

const unitTestHost = "unit.test"

const testTenantA = "ten_a"

type staticResolver map[string]netip.Addr

func (r staticResolver) LookupIPAddr(context.Context, string) ([]net.IPAddr, error) {
	out := make([]net.IPAddr, 0, len(r))
	for _, addr := range r {
		out = append(out, net.IPAddr{IP: net.ParseIP(addr.String())})
	}

	return out, nil
}

func (r staticResolver) LookupCNAME(_ context.Context, host string) ([]string, error) {
	return []string{host}, nil
}

// cnameResolver wraps staticResolver's IP lookups and returns a fixed
// canonical name regardless of the requested host, for denied_cname_suffixes
// tests.
type cnameResolver struct {
	staticResolver
	cnames []string
}

func (r cnameResolver) LookupCNAME(context.Context, string) ([]string, error) {
	return r.cnames, nil
}

type errorCNAMEResolver struct {
	staticResolver
}

func (r errorCNAMEResolver) LookupCNAME(context.Context, string) ([]string, error) {
	return nil, errors.New("injected CNAME lookup failure")
}

type hostResolver map[string]netip.Addr

func (r hostResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	addr, ok := r[host]
	if !ok {
		return nil, errors.New("host not found")
	}

	return []net.IPAddr{{IP: net.ParseIP(addr.String())}}, nil
}

func (r hostResolver) LookupCNAME(_ context.Context, host string) ([]string, error) {
	return []string{host}, nil
}

type sequenceResolver struct {
	host    string
	ips     []netip.Addr
	lookups atomic.Int32
}

func (r *sequenceResolver) LookupIPAddr(_ context.Context, host string) ([]net.IPAddr, error) {
	if host != r.host {
		return nil, errors.New("unexpected host")
	}

	idx := int(r.lookups.Add(1)) - 1
	if idx >= len(r.ips) {
		idx = len(r.ips) - 1
	}

	return []net.IPAddr{{IP: net.ParseIP(r.ips[idx].String())}}, nil
}

func (r *sequenceResolver) LookupCNAME(_ context.Context, host string) ([]string, error) {
	return []string{host}, nil
}

func requestStart(rawURL string, policy *strawpb.DestinationPolicy) *strawpb.RequestStart {
	return &strawpb.RequestStart{
		Mode:           strawpb.RequestMode_REQUEST_MODE_DECODED_HTTP,
		Method:         http.MethodPost,
		Url:            rawURL,
		DeadlineUnixMs: time.Now().Add(5 * time.Second).UnixMilli(),
		Headers:        []*strawpb.Header{{Name: "X-Append", Value: []byte("one")}, {Name: "X-Remove", Value: []byte("gone")}},
		InjectionOperations: []*strawpb.InjectionOperation{
			{Op: opSet, HeaderName: "X-Set", Value: []byte("two")},
			{Op: opSet, HeaderName: "Cookie", Value: []byte("session=abc")},
			{Op: opAppend, HeaderName: "X-Append", Value: []byte("two")},
			{Op: opRemove, HeaderName: "X-Remove"},
		},
		DestinationPolicy: policy,
	}
}

func tunnelStart(rawURL string, policy *strawpb.DestinationPolicy) *strawpb.RequestStart {
	return &strawpb.RequestStart{
		Mode:              strawpb.RequestMode_REQUEST_MODE_RAW_TUNNEL,
		Method:            http.MethodConnect,
		Url:               rawURL,
		DeadlineUnixMs:    time.Now().Add(5 * time.Second).UnixMilli(),
		RedirectPolicy:    strawpb.RedirectPolicy_REDIRECT_POLICY_NO_FOLLOW,
		DestinationPolicy: policy,
	}
}

func directPolicy(allowLoopback bool) *strawpb.DestinationPolicy {
	return &strawpb.DestinationPolicy{
		AllowLoopback:  allowLoopback,
		RedirectPolicy: strawpb.RedirectPolicy_REDIRECT_POLICY_NO_FOLLOW,
		ResolutionMode: strawpb.DestinationResolutionMode_DESTINATION_RESOLUTION_DIRECT_LOCAL,
	}
}

func terminalError(t *testing.T, frames []*strawpb.StreamFrame) *strawpb.ErrorFrame {
	t.Helper()

	errFrame := terminalErrorOrNil(frames)
	if errFrame == nil {
		t.Fatalf("terminal frame = %#v, want error", frames[len(frames)-1])
	}

	return errFrame
}

func terminalErrorOrNil(frames []*strawpb.StreamFrame) *strawpb.ErrorFrame {
	if len(frames) == 0 {
		return nil
	}

	return frames[len(frames)-1].GetError()
}

func rewriteHost(t *testing.T, raw, host string) string {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}
	_, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatalf("split server URL host: %v", err)
	}
	u.Host = net.JoinHostPort(host, port)

	return u.String()
}

func loopbackIP(t *testing.T, raw string) netip.Addr {
	t.Helper()

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse server URL: %v", err)
	}
	host, _, err := net.SplitHostPort(u.Host)
	if err != nil {
		t.Fatalf("split server URL host: %v", err)
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		t.Fatalf("parse server IP: %v", err)
	}

	return addr
}
