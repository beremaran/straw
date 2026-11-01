package egress

import (
	"context"
	"fmt"
	"net"
	"strings"
)

type defaultResolver struct {
	resolver *net.Resolver
}

func (r defaultResolver) LookupIPAddr(ctx context.Context, host string) ([]net.IPAddr, error) {
	ips, err := r.netResolver().LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("lookup IP %q: %w", host, err)
	}

	return ips, nil
}

func (r defaultResolver) LookupCNAME(ctx context.Context, host string) ([]string, error) {
	cname, err := r.netResolver().LookupCNAME(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("lookup CNAME %q: %w", host, err)
	}

	return []string{strings.TrimSuffix(strings.ToLower(cname), ".")}, nil
}

func (r defaultResolver) netResolver() *net.Resolver {
	if r.resolver != nil {
		return r.resolver
	}

	return net.DefaultResolver
}
