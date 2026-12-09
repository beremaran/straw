package wiretest

import (
	"crypto/tls"
	"errors"
)

const (
	extServerName                 uint16 = 0
	extStatusRequest              uint16 = 5
	extSupportedGroups            uint16 = 10
	extECPointFormats             uint16 = 11
	extSignatureAlgorithms        uint16 = 13
	extALPN                       uint16 = 16
	extSignedCertificateTimestamp uint16 = 18
	extPadding                    uint16 = 21
	extExtendedMasterSecret       uint16 = 23
	extCompressCertificate        uint16 = 27
	extSessionTicket              uint16 = 35
	extPreSharedKey               uint16 = 41
	extSupportedVersions          uint16 = 43
	extPSKKeyExchangeModes        uint16 = 45
	extKeyShare                   uint16 = 51
	extApplicationSettingsA       uint16 = 17513
	extApplicationSettingsB       uint16 = 17613
	extRenegotiationInfo          uint16 = 65281
	extEncryptedClientHello       uint16 = 0xfe0d
)

var (
	errInvalidClientHelloCipherSuites = errors.New("invalid ClientHello cipher suites")
	errTruncatedTLSHandshakeRecord    = errors.New("truncated TLS handshake record")
	errClientHelloNotFound            = errors.New("ClientHello not found")
	errInvalidUint16List              = errors.New("invalid uint16 list")
	errInvalidSupportedVersions       = errors.New("invalid supported versions")
)

var tlsExtensionNames = map[uint16]string{
	extServerName:                 "server_name",
	extStatusRequest:              "status_request",
	extSupportedGroups:            "supported_groups",
	extECPointFormats:             "ec_point_formats",
	extSignatureAlgorithms:        "signature_algorithms",
	extALPN:                       "application_layer_protocol_negotiation",
	extSignedCertificateTimestamp: "signed_certificate_timestamp",
	extPadding:                    "padding",
	extExtendedMasterSecret:       "extended_master_secret",
	extCompressCertificate:        "compress_certificate",
	extSessionTicket:              "session_ticket",
	extPreSharedKey:               "pre_shared_key",
	extSupportedVersions:          "supported_versions",
	extPSKKeyExchangeModes:        "psk_key_exchange_modes",
	extKeyShare:                   "key_share",
	extApplicationSettingsA:       "application_settings",
	extApplicationSettingsB:       "application_settings",
	extRenegotiationInfo:          "renegotiation_info",
	extEncryptedClientHello:       "encrypted_client_hello",
}

var signatureNames = map[tls.SignatureScheme]string{
	tls.ECDSAWithP256AndSHA256: "ECDSA_SECP256R1_SHA256",
	tls.PSSWithSHA256:          "RSA_PSS_RSAE_SHA256",
	tls.PKCS1WithSHA256:        "RSA_PKCS1_SHA256",
	tls.ECDSAWithP384AndSHA384: "ECDSA_SECP384R1_SHA384",
	tls.PSSWithSHA384:          "RSA_PSS_RSAE_SHA384",
	tls.PKCS1WithSHA384:        "RSA_PKCS1_SHA384",
	tls.PSSWithSHA512:          "RSA_PSS_RSAE_SHA512",
	tls.PKCS1WithSHA512:        "RSA_PKCS1_SHA512",
}

type ClientHello struct {
	CipherSuites        []string
	Extensions          []string
	SupportedVersions   []string
	SupportedGroups     []string
	SignatureAlgorithms []string
	KeyShares           []KeyShare
	ALPN                []string
}
type KeyShare struct {
	Group             string `json:"group"`
	KeyExchangeLength int    `json:"key_exchange_length"`
}

func ParseClientHello(records []byte) (ClientHello, error) {
	body, err := clientHelloBody(records)
	if err != nil {
		return ClientHello{}, err
	}

	return parseClientHelloBody(body)
}
