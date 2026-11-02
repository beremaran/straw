package objectstore

import (
	"bytes"
	"encoding/xml"
	"testing"
)

func FuzzDecodeS3List(f *testing.F) {
	f.Add([]byte(`<ListBucketResult><IsTruncated>false</IsTruncated><Contents><Key>a</Key><Size>1</Size></Contents></ListBucketResult>`))
	f.Add([]byte(`not-xml`))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 4<<20 {
			t.Skip()
		}
		page, err := decodeS3List(bytes.NewReader(raw))
		if err != nil {
			return
		}
		encoded, err := xml.Marshal(page)
		if err != nil {
			t.Fatalf("marshal accepted S3 list: %v", err)
		}
		roundTripped, err := decodeS3List(bytes.NewReader(encoded))
		if err != nil {
			t.Fatalf("decode marshaled S3 list: %v", err)
		}
		reencoded, marshalErr := xml.Marshal(roundTripped)
		if marshalErr != nil || !bytes.Equal(reencoded, encoded) {
			t.Fatalf("S3 list changed after XML round trip: got %#v, err %v", roundTripped, err)
		}
	})
}
