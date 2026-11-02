package control

import (
	"reflect"
	"testing"
)

func FuzzValidateRequest(f *testing.F) {
	f.Add([]byte(`{"method":"GET","url":"https://example.com"}`))
	f.Add([]byte(`{"method":"POST","url":"http://[::1]/","headers":[]}`))
	f.Add([]byte(`not-json`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 1<<20 {
			t.Skip()
		}
		validated, err := ValidateRequest(raw, 1<<20, 60_000)
		if err != nil {
			return
		}

		revalidated, err := ValidateRequest(raw, 1<<20, 60_000)
		if err != nil || !reflect.DeepEqual(revalidated, validated) {
			t.Fatalf("accepted request changed when validated again: got %#v, err %v", revalidated, err)
		}
	})
}
