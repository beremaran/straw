package catalog

import (
	"reflect"
	"testing"
)

func testBaseProfile() Profile {
	return Profile{
		Name:    "chrome_1",
		Client:  "Chrome",
		Version: "1",
		TLS: TLSSpec{
			CipherSuites: []Typed{{Value: 4865, Name: "TLS_AES_128_GCM_SHA256"}},
			Extensions: []Extension{
				{Type: "grease"},
				{Type: "sni"},
				{Type: "session_ticket"},
				{Type: "key_share", KeyShares: []KeyShare{{Group: Typed{Value: 29, Name: "X25519"}}}},
				{Type: "grease"},
			},
		},
		HTTP2: HTTP2Spec{ConnectionFlow: 1},
	}
}

func TestExpandProfilesAppendsAndReordersDerivedExtensions(t *testing.T) {
	t.Parallel()

	got, err := ExpandProfiles([]Profile{
		testBaseProfile(),
		{
			Name:               "chrome_1_PSK",
			Version:            "1_PSK",
			DeriveFrom:         "chrome_1",
			DropExtensionTypes: []string{"session_ticket"},
			ReplaceExtensions: []Extension{
				{Type: "key_share", KeyShares: []KeyShare{{Group: Typed{Value: 4588, Name: "X25519MLKEM768"}}}},
			},
			AppendExtensions: []Extension{{Type: "pre_shared_key", OmitEmptyPSK: true}},
			ExtensionOrder:   []string{"grease", "key_share", "sni", "grease", "pre_shared_key"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("expanded %d profiles, want 2", len(got))
	}
	want := testBaseProfile()
	want.Name = "chrome_1_PSK"
	want.Version = "1_PSK"
	want.TLS.Extensions = []Extension{
		{Type: "grease"},
		{Type: "key_share", KeyShares: []KeyShare{{Group: Typed{Value: 4588, Name: "X25519MLKEM768"}}}},
		{Type: "sni"},
		{Type: "grease"},
		{Type: "pre_shared_key", OmitEmptyPSK: true},
	}
	if !reflect.DeepEqual(got[1], want) {
		t.Fatalf("derived profile = %+v, want %+v", got[1], want)
	}
}

func TestExpandProfilesRejectsInvalidDerivations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		profiles []Profile
	}{
		{"unknown base", []Profile{{Name: "x_PSK", DeriveFrom: "missing"}}},
		{"derived base", []Profile{
			testBaseProfile(),
			{Name: "chrome_1_PSK", DeriveFrom: "chrome_1"},
			{Name: "chrome_1_PSK_PQ", DeriveFrom: "chrome_1_PSK"},
		}},
		{"client mismatch", []Profile{testBaseProfile(), {Name: "x_PSK", Client: "Firefox", DeriveFrom: "chrome_1"}}},
		{"defines tls", []Profile{testBaseProfile(), {Name: "x_PSK", DeriveFrom: "chrome_1", TLS: TLSSpec{Extensions: []Extension{{Type: "sni"}}}}}},
		{"drops absent type", []Profile{testBaseProfile(), {Name: "x_PSK", DeriveFrom: "chrome_1", DropExtensionTypes: []string{"alpn"}}}},
		{"replaces absent type", []Profile{testBaseProfile(), {Name: "x_PSK", DeriveFrom: "chrome_1", ReplaceExtensions: []Extension{{Type: "alpn"}}}}},
		{"order wrong length", []Profile{testBaseProfile(), {Name: "x_PSK", DeriveFrom: "chrome_1", ExtensionOrder: []string{"grease"}}}},
		{"order unknown type", []Profile{testBaseProfile(), {Name: "x_PSK", DeriveFrom: "chrome_1", ExtensionOrder: []string{"grease", "sni", "session_ticket", "key_share", "alpn"}}}},
		{"duplicate base", []Profile{testBaseProfile(), testBaseProfile()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := ExpandProfiles(tc.profiles); err == nil {
				t.Fatal("ExpandProfiles succeeded, want error")
			}
		})
	}
}
