package config

import (
	"fmt"
	"net/netip"
	"strings"

	"golang.org/x/net/idna"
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
