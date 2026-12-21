package config

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/beremaran/straw/server/internal/netpolicy"
)

func normalizeRawSuffix(rule *DestinationRule, raw string) error {
	raw = strings.TrimPrefix(raw, "*.")

	raw = strings.TrimPrefix(raw, ".")
	if raw == "" || strings.ContainsAny(raw, "*?/") {
		return snapshotError("suffix is malformed")
	}

	normalized, err := NormalizeHostPattern(raw)
	if err != nil {
		return err
	}

	_, ipErr := netip.ParseAddr(normalized)
	if ipErr == nil {
		return snapshotError("suffix rules must contain a hostname, not an IP")
	}

	rule.Normalized = normalized

	return nil
}

func normalizeRawCIDR(rule *DestinationRule, raw string) error {
	prefix, err := netip.ParsePrefix(raw)
	if err != nil {
		return snapshotError(fmt.Sprintf("raw_pattern %q is not a valid CIDR: %v", raw, err))
	}

	prefix = prefix.Masked()
	if rule.RuleType == destinationRuleTypePrivateRange && !prefix.Addr().IsPrivate() {
		return snapshotError("private_range must be a private CIDR")
	}

	rule.Normalized = prefix.String()

	return nil
}

func normalizeRawIP(rule *DestinationRule, raw string) error {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return wrapSnapshotError(err)
	}

	addr = addr.Unmap()
	if rule.RuleType == destinationRuleTypeMetadataIP && !netpolicy.IsMetadataIP(addr) {
		return snapshotError("metadata_ip is not a recognized metadata address")
	}

	rule.Normalized = addr.String()

	return nil
}

func validateNormalizedDestination(rule DestinationRule) error {
	if rule.Normalized == "" {
		return snapshotError("normalized destination is empty")
	}

	switch rule.RuleType {
	case destinationRuleTypeHost:
		return validateNormalizedHost(rule.Normalized, true)
	case destinationRuleTypeHostSuffix:
		return validateNormalizedHost(rule.Normalized, false)
	case destinationRuleTypeCNAMESuffix:
		return validateNormalizedHost(rule.Normalized, false)
	case destinationRuleTypeCIDR, destinationRuleTypePrivateRange:
		return validateNormalizedCIDR(rule.Normalized, rule.RuleType)
	case destinationRuleTypeIP, destinationRuleTypeMetadataIP:
		return validateNormalizedIP(rule.Normalized, rule.RuleType)
	default:
		return snapshotError("unsupported rule_type")
	}
}

func validateNormalizedHost(value string, rejectIP bool) error {
	if value == "" {
		return snapshotError("hostname normalization is empty")
	}

	normalized, err := NormalizeHostPattern(value)
	if err != nil || normalized != value {
		return snapshotError("hostname normalization is invalid")
	}

	if rejectIP {
		_, parseErr := netip.ParseAddr(value)
		if parseErr == nil {
			return snapshotError("host rules must contain a hostname, not an IP")
		}
	}

	return nil
}

func validateNormalizedCIDR(value, ruleType string) error {
	prefix, err := netip.ParsePrefix(value)
	if err != nil || prefix.String() != value {
		return snapshotError(fmt.Sprintf("normalized %q is not a valid masked CIDR", value))
	}

	if ruleType == destinationRuleTypePrivateRange && !prefix.Addr().IsPrivate() {
		return snapshotError("private_range must be a private CIDR")
	}

	return nil
}

func validateNormalizedIP(value, ruleType string) error {
	addr, err := netip.ParseAddr(value)
	if err != nil || addr.String() != value {
		return snapshotError("IP normalization is invalid")
	}

	if ruleType == destinationRuleTypeMetadataIP && !netpolicy.IsMetadataIP(addr) {
		return snapshotError("IP normalization is invalid")
	}

	return nil
}
