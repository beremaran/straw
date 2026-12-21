package config

import (
	"fmt"
)

func validatePools(pools []ExecutorPool) (map[string]struct{}, error) {
	ids := make(map[string]struct{}, len(pools))

	for _, pool := range pools {
		err := validatePool(pool, ids)
		if err != nil {
			return nil, err
		}

		ids[pool.ID] = struct{}{}
	}

	return ids, nil
}

func validatePool(pool ExecutorPool, ids map[string]struct{}) error {
	if pool.ID == "" || pool.ExecutorType == "" {
		return fmt.Errorf("%w: pool id and executor_type are required", ErrInvalidSnapshot)
	}

	if _, exists := ids[pool.ID]; exists {
		return fmt.Errorf("%w: duplicate pool %q", ErrInvalidSnapshot, pool.ID)
	}

	if !validSnapshotID(pool.ID) || !validSnapshotString(pool.ExecutorType, maxSnapshotStringBytes) {
		return fmt.Errorf("%w: pool %q has an invalid id or executor_type", ErrInvalidSnapshot, pool.ID)
	}

	err := validatePoolUpstreamProxy(pool)
	if err != nil {
		return err
	}

	err = validateStringList("pool tags", pool.Tags, maxSnapshotTagBytes)
	if err != nil {
		return err
	}

	return validatePoolRestrictions(pool)
}

func validatePoolUpstreamProxy(pool ExecutorPool) error {
	if pool.UpstreamProxy == nil {
		return nil
	}

	if !validSnapshotID(pool.UpstreamProxy.ID) {
		return fmt.Errorf("%w: pool %q has an invalid upstream proxy id", ErrInvalidSnapshot, pool.ID)
	}

	if !pool.UpstreamProxy.TrustedRemoteResolution {
		return fmt.Errorf("%w: pool %q upstream proxy must enable trusted_remote_resolution", ErrInvalidSnapshot, pool.ID)
	}

	return nil
}

func validatePoolRestrictions(pool ExecutorPool) error {
	for name, values := range map[string][]string{
		"allowed_ip_types":  pool.AllowedIPTypes,
		"allowed_countries": pool.AllowedCountries,
		"allowed_regions":   pool.AllowedRegions,
	} {
		err := validateStringList("pool "+name, values, maxSnapshotListBytes)
		if err != nil {
			return err
		}
	}

	for _, country := range pool.AllowedCountries {
		if _, ok := NormalizeCountryCode(country); !ok {
			return fmt.Errorf("%w: pool %q allowed_countries entry %q is not a two-letter code", errSnapshotFieldInvalid, pool.ID, country)
		}
	}

	return nil
}

func validateRoutes(routes []RoutingRule, pools map[string]struct{}) error {
	ids := make(map[string]struct{}, len(routes))
	for _, rule := range routes {
		if rule.ID == "" {
			return fmt.Errorf("%w: route id is required", ErrInvalidSnapshot)
		}

		if _, exists := ids[rule.ID]; exists {
			return fmt.Errorf("%w: duplicate route %q", ErrInvalidSnapshot, rule.ID)
		}

		ids[rule.ID] = struct{}{}
		if _, exists := pools[rule.TargetPoolID]; !exists {
			return fmt.Errorf("%w: route %q targets unknown pool %q", ErrInvalidSnapshot, rule.ID, rule.TargetPoolID)
		}

		if !validSnapshotID(rule.ID) || !validSnapshotID(rule.TargetPoolID) {
			return fmt.Errorf("%w: route %q has an invalid id or target_pool_id", ErrInvalidSnapshot, rule.ID)
		}

		if rule.AllowStickyFallback && rule.StickySessionTTLSeconds == 0 {
			return fmt.Errorf("%w: route %q enables sticky fallback without a sticky TTL", ErrInvalidSnapshot, rule.ID)
		}

		err := validateMatchConditions(rule.Match)
		if err != nil {
			return fmt.Errorf("%w: route %q match: %w", ErrInvalidSnapshot, rule.ID, err)
		}
	}

	return nil
}
