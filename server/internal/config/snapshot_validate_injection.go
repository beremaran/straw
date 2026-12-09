package config

import (
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/net/http/httpguts"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

func validateInjectionPolicies(policies []InjectionPolicy) error {
	ids := make(map[string]struct{}, len(policies))
	seenSet := make(map[string]struct{})

	for i := range policies {
		policy := &policies[i]
		if policy.ID == "" || !validSnapshotID(policy.ID) {
			return fmt.Errorf("%w: injection policy id is invalid", ErrInvalidSnapshot)
		}

		if _, exists := ids[policy.ID]; exists {
			return fmt.Errorf("%w: duplicate injection policy %q", ErrInvalidSnapshot, policy.ID)
		}

		ids[policy.ID] = struct{}{}

		err := validateInjectionOperations(policy, seenSet)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateInjectionOperations(policy *InjectionPolicy, seenSet map[string]struct{}) error {
	for i := range policy.Operations {
		op := &policy.Operations[i]

		value, err := validateInjectionOperation(policy.ID, *op)
		if err != nil {
			return err
		}

		op.value = value
		op.valueReady = true

		if policy.Enabled && op.Op == injectionOpSet {
			key := strings.ToLower(op.HeaderName)
			if _, exists := seenSet[key]; exists {
				return fmt.Errorf("%w: duplicate set operation for header %q", ErrInvalidSnapshot, op.HeaderName)
			}

			seenSet[key] = struct{}{}
		}
	}

	return nil
}

func validateInjectionOperation(policyID string, op InjectionOperation) ([]byte, error) {
	if op.Op != injectionOpSet && op.Op != injectionOpAppend && op.Op != injectionOpRemove {
		return nil, fmt.Errorf("%w: injection policy %q has an unsupported operation", ErrInvalidSnapshot, policyID)
	}

	if !validHTTPHeaderName(op.HeaderName) || !netpolicy.HeaderAllowed(op.HeaderName, netpolicy.HeaderInjection, nil) {
		return nil, fmt.Errorf("%w: injection policy %q has an invalid or denied header", ErrInvalidSnapshot, policyID)
	}

	value, err := base64.StdEncoding.DecodeString(op.ValueBase64)
	if err != nil || !httpguts.ValidHeaderFieldValue(string(value)) {
		return nil, fmt.Errorf("%w: injection policy %q has an invalid value", ErrInvalidSnapshot, policyID)
	}

	return value, nil
}
