package config

import (
	"fmt"

	strawpb "github.com/beremaran/straw/bindings/go/straw/v1"
	egress "github.com/beremaran/straw/sdks/go/egress"
)

func (e *EgressConfig) applyDefaults() {
	if e.WorkerID == "" {
		e.WorkerID = "egress-1"
	}

	if e.HeartbeatIntervalMs == 0 {
		e.HeartbeatIntervalMs = 5000
	}

	if e.HealthPort == 0 {
		e.HealthPort = defaultEgressHealthPort
	}

	e.Capabilities.applyDefaults()
	for i, country := range e.Capabilities.Countries {
		if normalized, ok := NormalizeCountryCode(country); ok {
			e.Capabilities.Countries[i] = normalized
		}
	}
	e.UpstreamConnectionPool.applyDefaults()

	if e.HTTP2.FallbackCacheTTLMS == 0 {
		e.HTTP2.FallbackCacheTTLMS = 300_000
	}

	e.NATS.applyDefaults()
}

func (p *EgressUpstreamConnectionPoolConfig) applyDefaults() {
	if !p.Enabled {
		return
	}

	if p.MaxIdleConnsPerHost == 0 {
		p.MaxIdleConnsPerHost = 8
	}

	if p.IdleTimeoutMS == 0 {
		p.IdleTimeoutMS = 30_000
	}

	if p.MaxLifetimeMS == 0 {
		p.MaxLifetimeMS = 300_000
	}
}

func (e EgressConfig) validate() error {
	if e.HealthPort < 1 || e.HealthPort > 65535 {
		return fmt.Errorf("%w: %d", errInvalidHealthPort, e.HealthPort)
	}

	if e.HeartbeatIntervalMs < 1 {
		return errInvalidHeartbeat
	}

	err := e.validateTuning()
	if err != nil {
		return err
	}

	for _, country := range e.Capabilities.Countries {
		if _, ok := NormalizeCountryCode(country); !ok {
			return fmt.Errorf("%w: %q", errInvalidEgressCountry, country)
		}
	}

	err = e.NATS.validate()
	if err != nil {
		return err
	}

	profileIDs := make(map[string]struct{}, len(e.UpstreamProxies))
	for _, profile := range e.UpstreamProxies {
		profileIDs[profile.ID] = struct{}{}
	}

	usedProfiles, err := e.validateAllowedPools(profileIDs)
	if err != nil {
		return err
	}

	return e.validateUsedUpstreamProxies(usedProfiles)
}

func (e EgressConfig) validateAllowedPools(profileIDs map[string]struct{}) (map[string]struct{}, error) {
	seenPools := make(map[string]struct{}, len(e.Capabilities.AllowedPools))
	usedProfiles := make(map[string]struct{}, len(profileIDs))

	for _, pool := range e.Capabilities.AllowedPools {
		if pool.PoolID == "" {
			return nil, fmt.Errorf("%w: capabilities.allowed_pools entry is missing pool_id", errInvalidEgressPoolRef)
		}

		if pool.DeploymentID != DefaultDeploymentID {
			return nil, fmt.Errorf("%w: capabilities.allowed_pools entry %q has unsupported deployment_id %q", errInvalidEgressPoolRef, pool.PoolID, pool.DeploymentID)
		}

		if _, duplicate := seenPools[pool.PoolID]; duplicate {
			return nil, fmt.Errorf("%w: %q", errDuplicateEgressPool, pool.PoolID)
		}

		seenPools[pool.PoolID] = struct{}{}
		if pool.UpstreamProxyID == "" {
			continue
		}

		if _, exists := profileIDs[pool.UpstreamProxyID]; !exists {
			return nil, fmt.Errorf("%w: pool %q references unknown profile %q", errInvalidUpstreamProxy, pool.PoolID, pool.UpstreamProxyID)
		}

		usedProfiles[pool.UpstreamProxyID] = struct{}{}
	}

	return usedProfiles, nil
}

func (e EgressConfig) validateUsedUpstreamProxies(usedProfiles map[string]struct{}) error {
	for _, profile := range e.UpstreamProxies {
		if _, used := usedProfiles[profile.ID]; !used {
			return fmt.Errorf("%w: profile %q is not referenced by an allowed pool", errInvalidUpstreamProxy, profile.ID)
		}
	}

	return nil
}

func (c *EgressCapabilities) applyDefaults() {
	if c.MaxConcurrency == 0 {
		c.MaxConcurrency = defaultEgressConcurrency
	}

	if len(c.SupportedIngressModes) == 0 {
		c.SupportedIngressModes = []string{
			egress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_REST],
			egress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_HTTP_PROXY],
			egress.IngressModeREST[strawpb.IngressMode_INGRESS_MODE_CONNECT],
		}
	}

	if len(c.AllowedPools) == 0 {
		c.AllowedPools = []EgressPoolRef{{DeploymentID: DefaultDeploymentID, PoolID: DefaultPoolID}}
	}

	for i := range c.AllowedPools {
		if c.AllowedPools[i].DeploymentID == "" {
			c.AllowedPools[i].DeploymentID = DefaultDeploymentID
		}
	}
}

func (n *NATSConfig) applyDefaults() {
	if len(n.Servers) == 0 {
		n.Servers = []string{defaultNATSServer}
	}

	if n.ReconnectAttempts == 0 {
		n.ReconnectAttempts = 10
	}

	if n.ReconnectWaitMS == 0 {
		n.ReconnectWaitMS = 2000
	}

	if n.PingIntervalMS == 0 {
		n.PingIntervalMS = 30000
	}

	if n.MaxPingFailures == 0 {
		n.MaxPingFailures = 3
	}
}
