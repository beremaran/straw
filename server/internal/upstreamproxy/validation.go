package upstreamproxy

import (
	"strings"

	strawpb "git.kwilabs.net/straw/straw-monorepo/bindings/go/straw/v1"
)

func ValidID(value string) bool {
	if len(value) == 0 || len(value) > maxIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-", rune(c)) {
			return false
		}
	}

	return true
}

func ValidInstruction(instruction *strawpb.UpstreamProxyInstruction) bool {
	if instruction == nil || !ValidID(instruction.GetUpstreamProxyId()) {
		return false
	}

	if sessionID := instruction.GetProviderSessionId(); sessionID != "" && !validProviderSessionID(sessionID) {
		return false
	}

	if country := instruction.GetCountry(); country != "" && !validCountry(country) {
		return false
	}

	return validText(instruction.GetRegion()) && validText(instruction.GetIpType())
}

func validProviderSessionID(value string) bool {
	if len(value) != providerSessionIDBytes {
		return false
	}

	for _, c := range []byte(value) {
		if !strings.ContainsRune("0123456789abcdef", rune(c)) {
			return false
		}
	}

	return true
}
