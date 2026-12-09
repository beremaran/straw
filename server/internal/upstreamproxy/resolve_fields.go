package upstreamproxy

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
	"git.kwilabs.net/straw/straw-monorepo/server/internal/proxytemplate"
)

func resolveDefaults(profileID string, configured Defaults, capabilities Capabilities) (defaults, error) {
	instruction := &strawpb.UpstreamProxyInstruction{
		UpstreamProxyId: profileID,
		Country:         configured.Country,
		Region:          configured.Region,
		IpType:          configured.IPType,
	}
	if !ValidInstruction(instruction) {
		return defaults{}, NewProfileError(profileID, reasonDefaultsInvalid, nil)
	}

	for _, constraint := range []struct {
		name         string
		value        string
		capabilities []string
	}{
		{name: "country", value: configured.Country, capabilities: capabilities.Countries},
		{name: "region", value: configured.Region, capabilities: capabilities.Regions},
		{name: "ip_type", value: configured.IPType, capabilities: capabilities.IPTypes},
	} {
		if constraint.value != "" && len(constraint.capabilities) != 0 && !slices.Contains(constraint.capabilities, constraint.value) {
			reason := fmt.Sprintf("%s: default %s contradicts worker capabilities", reasonDefaultsInvalid, constraint.name)

			return defaults{}, NewProfileError(profileID, reason, nil)
		}
	}

	return defaults{country: configured.Country, region: configured.Region, ipType: configured.IPType}, nil
}

func resolveAuth(profileID string, configured AuthConfig) (auth, error) {
	switch configured.Type {
	case AuthNone:
		if configured.UsernameEnv != "" || configured.PasswordEnv != "" || configured.UsernameTemplate != "" {
			return auth{}, NewProfileError(profileID, reasonAuthInvalid, nil)
		}

		return auth{}, nil
	case AuthBasic:
	default:
		return auth{}, NewProfileError(profileID, reasonAuthInvalid, nil)
	}

	username, password, err := resolveCredentials(profileID, configured)
	if err != nil {
		return auth{}, err
	}

	usernameTemplate, err := resolveUsernameTemplate(profileID, configured.UsernameTemplate)
	if err != nil {
		return auth{}, err
	}

	return auth{basic: true, username: username, password: password, usernameTemplate: usernameTemplate}, nil
}

func resolveCredentials(profileID string, configured AuthConfig) (string, string, error) {
	if !validEnvName(configured.UsernameEnv) {
		return "", "", NewProfileError(profileID, reasonUsernameEnvInvalid, nil)
	}

	username, exists := os.LookupEnv(configured.UsernameEnv)
	if !exists || username == "" {
		return "", "", NewProfileError(profileID, reasonUsernameEnvUnset, nil)
	}

	password, err := resolvePassword(profileID, configured.PasswordEnv)
	if err != nil {
		return "", "", err
	}

	if !validRenderedCredential(password) {
		return "", "", NewProfileError(profileID, reasonPasswordInvalid, nil)
	}

	return username, password, nil
}

func resolvePassword(profileID, environment string) (string, error) {
	if environment == "" {
		return "", nil
	}

	if !validEnvName(environment) {
		return "", NewProfileError(profileID, reasonPasswordEnvInvalid, nil)
	}

	password, exists := os.LookupEnv(environment)
	if !exists {
		return "", NewProfileError(profileID, reasonPasswordEnvUnset, nil)
	}

	return password, nil
}

func resolveUsernameTemplate(profileID, configured string) (*template.Template, error) {
	rawTemplate := configured
	if rawTemplate == "" {
		rawTemplate = defaultUsernameTemplate
	}

	if len(rawTemplate) > maxUsernameTemplate {
		return nil, NewProfileError(profileID, reasonUsernameTemplateInvalid, nil)
	}

	usernameTemplate, err := proxytemplate.Parse(profileID, rawTemplate)
	if err != nil {
		if errors.Is(err, proxytemplate.ErrUnsupportedFunction) {
			return nil, NewProfileError(profileID, reasonUsernameFunctionInvalid, err)
		}

		return nil, NewProfileError(profileID, reasonUsernameTemplateInvalid, err)
	}

	return usernameTemplate, nil
}

func validEnvName(name string) bool {
	if name == "" || len(name) > maxEnvNameBytes || !isASCIIAlpha(name[0]) && name[0] != '_' {
		return false
	}

	for _, c := range []byte(name[1:]) {
		if !isASCIIAlpha(c) && (c < '0' || c > '9') && c != '_' {
			return false
		}
	}

	return true
}

func isASCIIAlpha(c byte) bool {
	return c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

func validText(value string) bool {
	if value == "" {
		return true
	}

	if len(value) > maxRegionBytes || !utf8.ValidString(value) || strings.TrimSpace(value) != value {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

func validCountry(value string) bool {
	return len(value) == 2 && value[0] >= 'A' && value[0] <= 'Z' && value[1] >= 'A' && value[1] <= 'Z'
}
