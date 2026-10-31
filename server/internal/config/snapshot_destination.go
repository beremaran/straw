package config

import (
	"fmt"
	"net/netip"
	"strings"

	"golang.org/x/net/idna"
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
	metadataIP169254169254   = "169.254.169.254"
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
	if rule.RawPattern == "" {
		if !hasNormalizedDestination(*rule) {
			return snapshotError("raw_pattern is required")
		}

		err := canonicalizeLegacyDestination(rule)
		if err != nil {
			return fmt.Errorf("invalid legacy normalization: %w", err)
		}

		return nil
	}

	raw := strings.TrimSpace(rule.RawPattern)
	if raw == "" {
		return snapshotError("raw_pattern is invalid")
	}

	rule.NormalizedHost, rule.NormalizedCIDR, rule.NormalizedIP, rule.NormalizedName = "", "", "", ""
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
	normalized, err := normalizeHostPattern(raw)
	if err != nil {
		return err
	}

	_, ipErr := netip.ParseAddr(normalized)
	if ipErr == nil {
		return snapshotError("host rules must contain a hostname, not an IP")
	}

	rule.NormalizedHost = normalized

	return nil
}

func normalizeRawSuffix(rule *DenyRule, raw string) error {
	raw = strings.TrimPrefix(raw, "*.")

	raw = strings.TrimPrefix(raw, ".")
	if raw == "" || strings.ContainsAny(raw, "*?/") {
		return snapshotError("suffix is malformed")
	}

	normalized, err := normalizeHostPattern(raw)
	if err != nil {
		return err
	}

	_, ipErr := netip.ParseAddr(normalized)
	if ipErr == nil {
		return snapshotError("suffix rules must contain a hostname, not an IP")
	}

	if rule.RuleType == denyRuleTypeHostSuffix {
		rule.NormalizedHost = normalized
	} else {
		rule.NormalizedName = normalized
	}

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

	rule.NormalizedCIDR = prefix.String()

	return nil
}

func normalizeRawIP(rule *DenyRule, raw string) error {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return wrapSnapshotError(err)
	}

	addr = addr.Unmap()
	if rule.RuleType == denyRuleTypeMetadataIP && !isMetadataIP(addr) {
		return snapshotError("metadata_ip is not a recognized metadata address")
	}

	rule.NormalizedIP = addr.String()

	return nil
}

func canonicalizeLegacyDestination(rule *DenyRule) error {
	host, cidr, ip, name := rule.NormalizedHost, rule.NormalizedCIDR, rule.NormalizedIP, rule.NormalizedName

	rule.NormalizedHost, rule.NormalizedCIDR, rule.NormalizedIP, rule.NormalizedName = "", "", "", ""
	switch rule.RuleType {
	case denyRuleTypeHost:
		return normalizeRawHost(rule, host)
	case denyRuleTypeHostSuffix:
		return normalizeRawSuffix(rule, host)
	case denyRuleTypeCNAMESuffix:
		return normalizeRawSuffix(rule, name)
	case denyRuleTypeCIDR, denyRuleTypePrivateRange:
		return normalizeRawCIDR(rule, cidr)
	case denyRuleTypeIP, denyRuleTypeMetadataIP:
		return normalizeRawIP(rule, ip)
	default:
		return snapshotError("unsupported rule_type")
	}
}

func validateNormalizedDestination(rule DenyRule) error {
	if countNormalizedDestination(rule) != 1 {
		return snapshotError("exactly one normalized destination field is required")
	}

	switch rule.RuleType {
	case denyRuleTypeHost:
		return validateNormalizedHost(rule.NormalizedHost, true)
	case denyRuleTypeHostSuffix:
		return validateNormalizedHost(rule.NormalizedHost, false)
	case denyRuleTypeCNAMESuffix:
		return validateNormalizedHost(rule.NormalizedName, false)
	case denyRuleTypeCIDR, denyRuleTypePrivateRange:
		return validateNormalizedCIDR(rule)
	case denyRuleTypeIP, denyRuleTypeMetadataIP:
		return validateNormalizedIP(rule)
	default:
		return snapshotError("unsupported rule_type")
	}
}

func countNormalizedDestination(rule DenyRule) int {
	count := 0

	for _, value := range []string{rule.NormalizedHost, rule.NormalizedCIDR, rule.NormalizedIP, rule.NormalizedName} {
		if value != "" {
			count++
		}
	}

	return count
}

func validateNormalizedHost(value string, rejectIP bool) error {
	if value == "" {
		return snapshotError("hostname normalization is empty")
	}

	normalized, err := normalizeHostPattern(value)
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

func validateNormalizedCIDR(rule DenyRule) error {
	prefix, err := netip.ParsePrefix(rule.NormalizedCIDR)
	if err != nil || prefix.String() != rule.NormalizedCIDR {
		return snapshotError("CIDR normalization is invalid")
	}

	if rule.RuleType == denyRuleTypePrivateRange && !prefix.Addr().IsPrivate() {
		return snapshotError("private_range must be a private CIDR")
	}

	return nil
}

func validateNormalizedIP(rule DenyRule) error {
	addr, err := netip.ParseAddr(rule.NormalizedIP)
	if err != nil || addr.String() != rule.NormalizedIP {
		return snapshotError("IP normalization is invalid")
	}

	if rule.RuleType == denyRuleTypeMetadataIP && !isMetadataIP(addr) {
		return snapshotError("IP normalization is invalid")
	}

	return nil
}

func hasNormalizedDestination(rule DenyRule) bool {
	return rule.NormalizedHost != "" || rule.NormalizedCIDR != "" || rule.NormalizedIP != "" || rule.NormalizedName != ""
}

func normalizeHostPattern(raw string) (string, error) {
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

func isMetadataIP(addr netip.Addr) bool {
	for _, raw := range []string{metadataIP169254169254, "169.254.169.253", "169.254.170.2", "100.100.100.200", "100.100.100.201"} {
		if addr == netip.MustParseAddr(raw) {
			return true
		}
	}

	return false
}
