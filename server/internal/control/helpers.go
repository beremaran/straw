package control

import "slices"

func subset(values, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}

	for _, value := range values {
		if !slices.Contains(allowed, value) {
			return false
		}
	}

	return true
}
