package egressproto

import "math"

func IntFromUint64(n uint64) int {
	if n > math.MaxInt {
		return math.MaxInt
	}

	return int(n)
}

func Uint64FromInt(n int) uint64 {
	if n <= 0 {
		return 0
	}

	return uint64(n)
}
