package upstreamproxy

import (
	"encoding/base64"
	"strings"
	"unicode"
	"unicode/utf8"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func (p Profile) renderUsername(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	data := usernameData{
		Username: p.auth.username,
		Session:  instruction.GetProviderSessionId(),
		Country:  firstNonEmpty(instruction.GetCountry(), p.defaults.country),
		Region:   firstNonEmpty(instruction.GetRegion(), p.defaults.region),
		IPType:   firstNonEmpty(instruction.GetIpType(), p.defaults.ipType),
	}

	var rendered boundedCredentialBuffer

	err := p.auth.usernameTemplate.Execute(&rendered, data)
	if err != nil {
		return "", NewProfileError(p.id, reasonUsernameRenderingFailed, err)
	}

	username := rendered.String()
	if username == "" || strings.Contains(username, ":") || !validRenderedCredential(username) {
		return "", NewProfileError(p.id, reasonRenderedUsernameInvalid, nil)
	}

	return username, nil
}

func (p Profile) ProxyAuthorization(instruction *strawpb.UpstreamProxyInstruction) (string, error) {
	if !p.auth.basic {
		return "", nil
	}

	username, err := p.renderUsername(instruction)
	if err != nil {
		return "", err
	}

	if !validRenderedCredential(p.auth.password) {
		return "", NewProfileError(p.id, reasonPasswordInvalid, nil)
	}

	value := "Basic " + base64.StdEncoding.EncodeToString([]byte(username+":"+p.auth.password))
	if len(value) > maxAuthorizationBytes {
		return "", NewProfileError(p.id, reasonAuthorizationTooLarge, nil)
	}

	return value, nil
}

func validRenderedCredential(value string) bool {
	if len(value) > maxRenderedCredential || !utf8.ValidString(value) {
		return false
	}

	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}

	return true
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}

	return fallback
}

type boundedCredentialBuffer struct {
	value []byte
}

func (b *boundedCredentialBuffer) Write(value []byte) (int, error) {
	if len(value) > maxRenderedCredential-len(b.value) {
		return 0, NewProfileError("", reasonCredentialTooLarge, nil)
	}

	b.value = append(b.value, value...)

	return len(value), nil
}

func (b *boundedCredentialBuffer) String() string {
	return string(b.value)
}
