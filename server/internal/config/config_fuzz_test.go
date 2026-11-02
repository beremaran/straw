package config

import (
	"encoding/json"
	"reflect"
	"testing"
)

func FuzzConfigJSON(f *testing.F) {
	f.Add([]byte(`{"config_version":"v1","control":{}}`))
	f.Add([]byte(`{"config_version":1,"default_timeout_ms":60000,"max_timeout_ms":300000}`))
	f.Add([]byte(`not-json`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > maxConfigFileBytes {
			t.Skip()
		}
		file, err := decodeFile(raw)
		if err == nil {
			encoded, err := json.Marshal(file)
			if err != nil {
				t.Fatalf("marshal accepted config: %v", err)
			}
			redecoded, err := decodeFile(encoded)
			if err != nil || !reflect.DeepEqual(redecoded, file) {
				t.Fatalf("accepted config changed after JSON round trip: got %#v, err %v", redecoded, err)
			}
		}
	})
}
