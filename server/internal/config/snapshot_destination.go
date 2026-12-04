package config

import (
	"fmt"
	"net/netip"
	"strings"

	"golang.org/x/net/idna"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

const (
	destinationRuleTypeHost            = "host"
	destinationRuleTypeHostSuffix      = "host_suffix"
	destinationRuleTypeCIDR            = "cidr"
	destinationRuleTypeIP              = "ip"
	destinationRuleTypeCNAMESuffix     = "cname_suffix"
	destinationRuleTypeMetadataIP      = "metadata_ip"
	destinationRuleTypePrivateRange    = "private_range"
	destinationRuleActionDeny          = "deny"
	destinationRuleActionAllowOverride = "allow_override"
)

var snapshotIDNA = idna.New(idna.MapForLookup(), idna.VerifyDNSLength(true))

func validateDestinationRules(rules []DestinationRule) error {
	ids := make(map[string]struct{}, len(rules))
	for _, rule := range rules {
		if rule.ID == "" || !validSnapshotID(rule.ID) {
			return fmt.Errorf("%w: destination rule id is invalid", ErrInvalidSnapshot)
		}

		if _, exists := ids[rule.ID]; exists {
			return fmt.Errorf("%w: duplicate destination rule %q", ErrInvalidSnapshot, rule.ID)
		}

		ids[rule.ID] = struct{}{}
		if rule.Action != destinationRuleActionDeny && rule.Action != destinationRuleActionAllowOverride {
			return fmt.Errorf("%w: destination rule %q has unsupported action", ErrInvalidSnapshot, rule.ID)
		}

		if !validSnapshotString(rule.Reason, maxSnapshotStringBytes) {
			return fmt.Errorf("%w: destination rule %q has an invalid reason", ErrInvalidSnapshot, rule.ID)
		}

		err := validateNormalizedDestination(rule)
		if err != nil {
			return fmt.Errorf("%w: destination rule %q: %w", ErrInvalidSnapshot, rule.ID, err)
		}
	}

	return nil
}

func normalizeDestinationRules(rules []DestinationRule) error {
	for i := range rules {
		rule := &rules[i]

		err := normalizeDestinationRule(rule)
		if err != nil {
			return fmt.Errorf("%w: destination rule %q raw_pattern is invalid: %w", ErrInvalidSnapshot, rule.ID, err)
		}
	}

	return nil
}

func normalizeDestinationRule(rule *DestinationRule) error {
	raw := strings.TrimSpace(rule.RawPattern)
	if raw == "" {
		return snapshotError("raw_pattern is required")
	}

	rule.Normalized = ""
	switch rule.RuleType {
	case destinationRuleTypeHost:
		return normalizeRawHost(rule, raw)
	case destinationRuleTypeHostSuffix, destinationRuleTypeCNAMESuffix:
		return normalizeRawSuffix(rule, raw)
	case destinationRuleTypeCIDR, destinationRuleTypePrivateRange:
		return normalizeRawCIDR(rule, raw)
	case destinationRuleTypeIP, destinationRuleTypeMetadataIP:
		return normalizeRawIP(rule, raw)
	default:
		return snapshotError("unsupported rule_type")
	}
}

func normalizeRawHost(rule *DestinationRule, raw string) error {
	normalized, err := NormalizeHostPattern(raw)
	if err != nil {
		return err
	}

	_, ipErr := netip.ParseAddr(normalized)
	if ipErr == nil {
		return snapshotError("host rules must contain a hostname, not an IP")
	}

	rule.Normalized = normalized

	return nil
}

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
		return wrapSnapshotError(err)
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
		return snapshotError("CIDR normalization is invalid")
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

// NormalizeHostPattern is the single canonical normalizer for raw destination
// hosts (destination rule patterns, target hosts, and request URL hosts). It lowercases, trims
// surrounding space and a single trailing dot, rejects empty hosts or hosts with
// embedded whitespace/slashes, unmaps IPv4-mapped IPv6 literals, verifies IDNA with
// a 253-byte cap, and validates hostname labels. The returned string is the exact
// IDNA identity both the config path (PrepareSnapshot) and the Control path
// (inbound requests) must normalize to.
func NormalizeHostPattern(raw string) (string, error) {
	raw = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if raw == "" || strings.ContainsAny(raw, " /\\\t\r\n") {
		return "", snapshotError("hostname is empty or contains invalid characters")
	}

	addr, err := netip.ParseAddr(raw)
	if err == nil {
		return addr.Unmap().String(), nil
	}

	ascii, err := snapshotIDNA.ToASCII(raw)
	if err != nil || ascii == "" || len(ascii) > 253 {
		return "", snapshotError("hostname is not valid IDNA")
	}

	ascii = strings.ToLower(strings.TrimSuffix(ascii, "."))

	err = validateHostnameLabels(ascii)
	if err != nil {
		return "", err
	}

	return ascii, nil
}

func validateHostnameLabels(host string) error {
	for label := range strings.SplitSeq(host, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return snapshotError("hostname label is invalid")
		}

		err := validateHostnameLabel(label)
		if err != nil {
			return err
		}
	}

	return nil
}

func validateHostnameLabel(label string) error {
	for _, c := range []byte(label) {
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' {
			continue
		}

		return snapshotError("hostname label contains an invalid character")
	}

	return nil
}
