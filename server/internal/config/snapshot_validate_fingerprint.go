package config

import (
	"fmt"
)

func validateFingerprintProfiles(profiles []FingerprintProfile) error {
	seen := make(map[string]struct{}, len(profiles))
	for _, profile := range profiles {
		err := validateFingerprintProfile(profile, seen)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateFingerprintProfile(profile FingerprintProfile, seen map[string]struct{}) error {
	if profile.Name == "" || !validSnapshotString(profile.Name, maxSnapshotListBytes) {
		return fmt.Errorf("%w: fingerprint profile name is invalid", ErrInvalidSnapshot)
	}

	if _, exists := seen[profile.Name]; exists {
		return fmt.Errorf("%w: duplicate fingerprint profile %q", ErrInvalidSnapshot, profile.Name)
	}

	seen[profile.Name] = struct{}{}
	if profile.ScopeType != "" && profile.ScopeType != "global" {
		return fmt.Errorf("%w: fingerprint profile %q has unsupported scope_type", ErrInvalidSnapshot, profile.Name)
	}

	if profile.Name == "default" {
		return nil
	}

	return validateFingerprintMetadata(profile)
}

func validateFingerprintMetadata(profile FingerprintProfile) error {
	if profile.Enabled && (!profile.SupportedByWorker || profile.ExecutorType == "" || profile.ProfileRef == "" || profile.ContractRevision == "") {
		return fmt.Errorf("%w: enabled fingerprint profile %q is not executable", ErrInvalidSnapshot, profile.Name)
	}

	if !validSnapshotString(profile.ExecutorType, maxSnapshotListBytes) || !validSnapshotString(profile.ProfileRef, maxSnapshotListBytes) || !validSnapshotString(profile.ContractRevision, maxSnapshotListBytes) {
		return fmt.Errorf("%w: fingerprint profile %q has invalid metadata", ErrInvalidSnapshot, profile.Name)
	}

	return nil
}
