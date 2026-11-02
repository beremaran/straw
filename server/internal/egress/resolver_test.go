package egress

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
)

func TestDefaultResolverUsesConfiguredNetResolver(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	resolver := defaultResolver{resolver: &net.Resolver{
		PreferGo: true,
		Dial: func(context.Context, string, string) (net.Conn, error) {
			calls.Add(1)

			return nil, errors.New("injected resolver dial")
		},
	}}

	_, err := resolver.LookupIPAddr(context.Background(), "target.example")
	if err == nil {
		t.Fatal("LookupIPAddr() error = nil, want injected resolver failure")
	}
	if calls.Load() == 0 {
		t.Fatal("LookupIPAddr() did not use the configured net.Resolver")
	}

	previousCalls := calls.Load()
	_, err = resolver.LookupCNAME(context.Background(), "target.example")
	if err == nil {
		t.Fatal("LookupCNAME() error = nil, want injected resolver failure")
	}
	if calls.Load() == previousCalls {
		t.Fatal("LookupCNAME() did not use the configured net.Resolver")
	}
}
