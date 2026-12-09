package config

import (
	"fmt"
	"strings"

	egress "git.kwilabs.net/straw/straw-monorepo/sdks/go/egress"
)

func validateWorkerSettings(settings []WorkerSetting) error {
	ids := make(map[string]struct{}, len(settings))
	for _, worker := range settings {
		if worker.WorkerID == "" {
			return fmt.Errorf("%w: worker_id is required", ErrInvalidSnapshot)
		}

		if _, exists := ids[worker.WorkerID]; exists {
			return fmt.Errorf("%w: duplicate worker setting %q", ErrInvalidSnapshot, worker.WorkerID)
		}

		if !validSnapshotID(worker.WorkerID) {
			return fmt.Errorf("%w: worker setting %q has an invalid worker_id", ErrInvalidSnapshot, worker.WorkerID)
		}

		ids[worker.WorkerID] = struct{}{}
	}

	return nil
}

func validateMatchConditions(match MatchConditions) error {
	err := validateStringList("tags", match.Tags, maxSnapshotTagBytes)
	if err != nil {
		return err
	}

	err = validateMatchCountry(match.Country)
	if err != nil {
		return err
	}

	err = validateMatchValues(match)
	if err != nil {
		return err
	}

	return validateMatchHost(match.TargetHost)
}

func validateMatchCountry(country string) error {
	if country != "" && (len(country) != 2 || strings.ToUpper(country) != country || !asciiLetters(country)) {
		return fmt.Errorf("%w: country must be an uppercase two-letter code", errSnapshotFieldInvalid)
	}

	return nil
}

func validateMatchValues(match MatchConditions) error {
	values := map[string]string{"region": match.Region, "ip_type": match.IPType, "ingress_type": match.IngressType}
	for name, value := range values {
		if value != "" && (!validSnapshotString(value, maxSnapshotListBytes) || strings.TrimSpace(value) != value) {
			return fmt.Errorf("%w: %s is invalid", errSnapshotFieldInvalid, name)
		}
	}

	if match.IngressType != "" {
		if _, ok := egress.IngressModeFromREST[match.IngressType]; !ok {
			return fmt.Errorf("%w: ingress_type is unsupported", errSnapshotFieldInvalid)
		}
	}

	return nil
}

func validateMatchHost(host string) error {
	if host == "" {
		return nil
	}

	pattern := strings.TrimPrefix(host, "*.")

	normalized, err := NormalizeHostPattern(pattern)
	if err != nil {
		return fmt.Errorf("%w: target_host is invalid: %w", errSnapshotFieldInvalid, err)
	}

	if host != normalized && host != "*."+normalized {
		return fmt.Errorf("%w: target_host must be normalized", errSnapshotFieldInvalid)
	}

	return nil
}
