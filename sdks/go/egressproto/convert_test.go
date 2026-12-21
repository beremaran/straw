package egressproto

import "testing"

func TestUint64FromIntPreservesNonnegativeSizes(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		value int
		want  uint64
	}{{value: -1, want: 0}, {value: 0, want: 0}, {value: 7, want: 7}} {
		if got := Uint64FromInt(tt.value); got != tt.want {
			t.Errorf("Uint64FromInt(%d) = %d, want %d", tt.value, got, tt.want)
		}
	}
}
