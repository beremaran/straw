package config

import "strings"

func NormalizeCountryCode(code string) (string, bool) {
	if len(code) != 2 || !asciiLetters(code) {
		return "", false
	}

	return strings.ToUpper(code), true
}
