package config

import "fmt"

func (e EgressConfig) validateTuning() error {
	if e.Capabilities.MaxConcurrency < 1 {
		return fmt.Errorf("%w: capabilities.max_concurrency must be positive", errInvalidEgressTuning)
	}

	if e.HTTP2.FallbackCacheTTLMS < 1 {
		return fmt.Errorf("%w: http2.fallback_cache_ttl_ms must be positive", errInvalidEgressTuning)
	}

	pool := e.UpstreamConnectionPool
	if !pool.Enabled {
		return nil
	}

	for _, check := range []struct {
		path  string
		value int
	}{
		{path: "upstream_connection_pool.max_idle_conns_per_host", value: pool.MaxIdleConnsPerHost},
		{path: "upstream_connection_pool.idle_timeout_ms", value: pool.IdleTimeoutMS},
		{path: "upstream_connection_pool.max_lifetime_ms", value: pool.MaxLifetimeMS},
	} {
		if check.value < 1 {
			return fmt.Errorf("%w: %s must be positive", errInvalidEgressTuning, check.path)
		}
	}

	if pool.MaxLifetimeMS < pool.IdleTimeoutMS {
		return fmt.Errorf("%w: upstream_connection_pool.max_lifetime_ms must not be less than upstream_connection_pool.idle_timeout_ms", errInvalidEgressTuning)
	}

	return nil
}
