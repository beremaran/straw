package config

import (
	"fmt"
	"net/netip"
	"strings"

	"golang.org/x/net/idna"

	"git.kwilabs.net/straw/straw-monorepo/server/internal/netpolicy"
)

const (
	denyRuleTypeHost         = "host"
	denyRuleTypeHostSuffix   = "host_suffix"
	denyRuleTypeCIDR         = "cidr"
	denyRuleTypeIP           = "ip"
	denyRuleTypeCNAMESuffix  = "cname_suffix"
	denyRuleTypeMetadataIP   = "metadata_ip"
	denyRuleTypePrivateRange = "private_range"
	denyRuleActionDeny       = "deny"
	denyRuleActionAllow      = "allow_override"
)

var snapshotIDNA = idna.New(idna.MapForLookup(), idna.VerifyDNSLength(true))

func validateDestinationRules(rules []DenyRule) error {
	ids := make(map[string]struct{}, len(rules))
	for _, rule := range rules {
		if rule.ID == "" || !validSnapshotID(rule.ID) {
			return fmt.Errorf("%w: destination rule id is invalid", ErrInvalidSnapshot)
		}

		if _, exists := ids[rule.ID]; exists {
			return fmt.Errorf("%w: duplicate destination rule %q", ErrInvalidSnapshot, rule.ID)
		}

		ids[rule.ID] = struct{}{}
		if rule.Action != denyRuleActionDeny && rule.Action != denyRuleActionAllow {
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

func normalizeDestinationRules(rules []DenyRule) error {
	for i := range rules {
		rule := &rules[i]

		err := normalizeDestinationRule(rule)
		if err != nil {
			return fmt.Errorf("%w: destination rule %q raw_pattern is invalid: %w", ErrInvalidSnapshot, rule.ID, err)
		}
	}

	return nil
}

func normalizeDestinationRule(rule *DenyRule) error {
	raw := strings.TrimSpace(rule.RawPattern)
	if raw == "" {
		return snapshotError("raw_pattern is required")
	}

	rule.Normalized = ""
	switch rule.RuleType {
	case denyRuleTypeHost:
		return normalizeRawHost(rule, raw)
	case denyRuleTypeHostSuffix, denyRuleTypeCNAMESuffix:
		return normalizeRawSuffix(rule, raw)
	case denyRuleTypeCIDR, denyRuleTypePrivateRange:
		return normalizeRawCIDR(rule, raw)
	case denyRuleTypeIP, denyRuleTypeMetadataIP:
		return normalizeRawIP(rule, raw)
	default:
		return snapshotError("unsupported rule_type")
	}
}

func normalizeRawHost(rule *DenyRule, raw string) error {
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

func normalizeRawSuffix(rule *DenyRule, raw string) error {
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

func normalizeRawCIDR(rule *DenyRule, raw string) error {
	prefix, err := netip.ParsePrefix(raw)
	if err != nil {
		return wrapSnapshotError(err)
	}

	prefix = prefix.Masked()
	if rule.RuleType == denyRuleTypePrivateRange && !prefix.Addr().IsPrivate() {
		return snapshotError("private_range must be a private CIDR")
	}

	rule.Normalized = prefix.String()

	return nil
}

func normalizeRawIP(rule *DenyRule, raw string) error {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return wrapSnapshotError(err)
	}

	addr = addr.Unmap()
	if rule.RuleType == denyRuleTypeMetadataIP && !netpolicy.IsMetadataIP(addr) {
		return snapshotError("metadata_ip is not a recognized metadata address")
	}

	rule.Normalized = addr.String()

	return nil
}

func validateNormalizedDestination(rule DenyRule) error {
	if rule.Normalized == "" {
		return snapshotError("normalized destination is empty")
	}

	switch rule.RuleType {
	case denyRuleTypeHost:
		return validateNormalizedHost(rule.Normalized, true)
	case denyRuleTypeHostSuffix:
		return validateNormalizedHost(rule.Normalized, false)
	case denyRuleTypeCNAMESuffix:
		return validateNormalizedHost(rule.Normalized, false)
	case denyRuleTypeCIDR, denyRuleTypePrivateRange:
		return validateNormalizedCIDR(rule.Normalized, rule.RuleType)
	case denyRuleTypeIP, denyRuleTypeMetadataIP:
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

	if ruleType == denyRuleTypePrivateRange && !prefix.Addr().IsPrivate() {
		return snapshotError("private_range must be a private CIDR")
	}

	return nil
}

func validateNormalizedIP(value, ruleType string) error {
	addr, err := netip.ParseAddr(value)
	if err != nil || addr.String() != value {
		return snapshotError("IP normalization is invalid")
	}

	if ruleType == denyRuleTypeMetadataIP && !netpolicy.IsMetadataIP(addr) {
		return snapshotError("IP normalization is invalid")
	}

	return nil
}

// NormalizeHostPattern is the single canonical normalizer for raw destination
// hosts (deny patterns, target hosts, and request URL hosts). It lowercases, trims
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
