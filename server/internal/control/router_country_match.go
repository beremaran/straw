package control

import "strings"

func matchesCountry(want, got string) bool {
	return want == "" || (got != "" && strings.EqualFold(want, got))
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(value, want) {
			return true
		}
	}

	return false
}

func subsetFold(values, allowed []string) bool {
	for _, value := range values {
		if !containsFold(allowed, value) {
			return false
		}
	}

	return true
}
