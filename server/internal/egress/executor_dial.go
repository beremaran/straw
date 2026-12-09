package egress

import (
	"context"
	"errors"
	"net"
	"net/netip"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (e *Executor) poolKey(ctx context.Context, deploymentID string, target target, start *strawpb.RequestStart) (upstreamPoolKey, *executionError) {
	ips, failure := e.validatedIPs(ctx, target.host, start.GetDestinationPolicy())
	if failure != nil {
		return upstreamPoolKey{}, failure
	}

	useHTTP2 := e.http2Enabled && schemeFromURL(start.GetUrl()) == schemeHTTPS && !e.isHTTP11Only(target.host)

	key := upstreamPoolKey{
		deploymentID:       deploymentID,
		resolutionMode:     start.GetDestinationPolicy().GetResolutionMode(),
		scheme:             schemeFromURL(start.GetUrl()),
		host:               target.host,
		port:               target.port,
		dialIP:             ips[0].String(),
		fingerprintProfile: start.GetFingerprintInstruction().GetProfileName(),
		useHTTP2:           useHTTP2,
	}

	if e.pool != nil {
		e.pool.discardStale(key, ips)
	}

	return key, nil
}

func (e *Executor) dialValidated(ctx context.Context, network, address string, policy *strawpb.DestinationPolicy) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_EXECUTOR_INTERNAL_ERROR, invalidRequestStartFact)
	}

	ips, failure := e.validatedIPs(ctx, host, policy)
	if failure != nil {
		return nil, failure
	}

	return e.dialContext(ctx, network, net.JoinHostPort(ips[0].String(), port))
}

func (e *Executor) validatedIPs(ctx context.Context, host string, policy *strawpb.DestinationPolicy) ([]netip.Addr, *executionError) {
	ips, err := e.resolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, timeoutFailure()
		}

		return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE, dnsNoRecordsFact)
	}

	out := make([]netip.Addr, 0, len(ips))

	for _, ip := range ips {
		addr, ok := netIPAddr(ip)
		if !ok {
			return nil, executorFailure(strawpb.ErrorCode_ERROR_CODE_UPSTREAM_DNS_FAILURE, dnsNoRecordsFact)
		}

		failure := validateResolvedIP(policy, addr)
		if failure != nil {
			return nil, failure
		}

		out = append(out, addr)
	}

	failure := validateCNAMESuffixPolicy(ctx, e.resolver, host, policy)
	if failure != nil {
		return nil, failure
	}

	return out, nil
}
