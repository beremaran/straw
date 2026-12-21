package catalog

import "strings"

const defaultProfileName = "chrome_146"

type Profile struct {
	Name        string `json:"name"`
	Client      string `json:"client"`
	Version     string `json:"version"`
	RandomOrder bool   `json:"random_extension_order,omitempty"`

	DeriveFrom         string      `json:"derive_from,omitempty"`
	ExtensionOrder     []string    `json:"extension_order,omitempty"`
	AppendExtensions   []Extension `json:"append_extensions,omitempty"`
	DropExtensionTypes []string    `json:"drop_extension_types,omitempty"`
	ReplaceExtensions  []Extension `json:"replace_extensions,omitempty"`

	Seed []byte `json:"seed,omitempty"`

	StreamID uint32 `json:"stream_id,omitempty"`

	AllowHTTP bool `json:"allow_http,omitempty"`

	TLS   TLSSpec   `json:"tls"`
	HTTP2 HTTP2Spec `json:"http2"`
}

type TLSSpec struct {
	CipherSuites       []Typed     `json:"cipher_suites"`
	CompressionMethods []Typed     `json:"compression_methods"`
	Extensions         []Extension `json:"extensions"`
}

type Typed struct {
	Value int    `json:"value"`
	Name  string `json:"name,omitempty"`
}

type Extension struct {
	Type string `json:"type"`

	KeyShares []KeyShare `json:"key_shares,omitempty"`

	ServerName string `json:"server_name,omitempty"`

	ALPN []string `json:"alpn,omitempty"`

	SupportedProtocols []string `json:"supported_protocols,omitempty"`

	Curves []Typed `json:"curves,omitempty"`

	Points []Typed `json:"points,omitempty"`

	SignatureSchemes []Typed `json:"signature_schemes,omitempty"`

	Versions []Typed `json:"versions,omitempty"`

	PSKModes []Typed `json:"psk_modes,omitempty"`

	CertCompression []Typed `json:"cert_compression,omitempty"`

	OmitEmptyPSK bool `json:"omit_empty_psk,omitempty"`

	PaddingStyle string `json:"padding_style,omitempty"`

	FakeRecordSizeLimit int `json:"fake_record_size_limit,omitempty"`

	GenericID   int    `json:"generic_id,omitempty"`
	GenericData []byte `json:"generic_data,omitempty"`

	Renegotiation string `json:"renegotiation,omitempty"`

	ECHCipherSuites []ECHCipherSuite `json:"ech_cipher_suites,omitempty"`
	ECHPayloadLens  []int            `json:"ech_payload_lens,omitempty"`
}

type KeyShare struct {
	Group Typed  `json:"group"`
	Data  []byte `json:"data,omitempty"`
}

type ECHCipherSuite struct {
	KDF  Typed `json:"kdf"`
	AEAD Typed `json:"aead"`
}

type HTTP2Spec struct {
	Settings          []Setting      `json:"settings,omitempty"`
	PseudoHeaderOrder []string       `json:"pseudo_header_order,omitempty"`
	ConnectionFlow    uint32         `json:"connection_flow,omitempty"`
	HeaderPriority    *PrioritySpec  `json:"header_priority,omitempty"`
	Priorities        []PrioritySpec `json:"priorities,omitempty"`
}

type Setting struct {
	ID    int    `json:"id"`
	Name  string `json:"name,omitempty"`
	Value uint32 `json:"value"`
}

type PrioritySpec struct {
	StreamID  uint32 `json:"stream_id,omitempty"`
	StreamDep uint32 `json:"stream_dep,omitempty"`
	Weight    uint8  `json:"weight,omitempty"`
	Exclusive bool   `json:"exclusive,omitempty"`
}

func FamilyFileName(client string) string {
	name := strings.ToLower(client)
	name = strings.ReplaceAll(name, " ", "_")
	return name
}
