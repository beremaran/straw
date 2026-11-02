// Package wiretest contains helpers for observing TLS and HTTP wire behavior in tests.
package wiretest

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

const (
	profileGoldenGREASE        = "GREASE"
	clientRandomSize           = 32
	handshakeRecordType        = 22
	handshakeRecordHeaderSize  = 5
	handshakeMessageHeaderSize = 4
	clientHelloMessageType     = 1
	uint16Size                 = 2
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

// ClientHello contains normalized fields parsed from a TLS ClientHello record.
type ClientHello struct {
	CipherSuites        []string
	Extensions          []string
	SupportedVersions   []string
	SupportedGroups     []string
	SignatureAlgorithms []string
	KeyShares           []KeyShare
	ALPN                []string
}

// KeyShare records a ClientHello key share group and its encoded length.
type KeyShare struct {
	Group             string `json:"group"`
	KeyExchangeLength int    `json:"key_exchange_length"`
}

// ParseClientHello parses the first ClientHello from captured TLS records.
func ParseClientHello(records []byte) (ClientHello, error) {
	body, err := clientHelloBody(records)
	if err != nil {
		return ClientHello{}, err
	}

	return parseClientHelloBody(body)
}

func parseClientHelloBody(body []byte) (ClientHello, error) {
	reader := byteReader{data: body}

	_, err := reader.u16()
	if err != nil {
		return ClientHello{}, err
	}

	err = reader.skip(clientRandomSize)
	if err != nil {
		return ClientHello{}, err
	}

	sessionLength, err := reader.u8()
	if err != nil {
		return ClientHello{}, err
	}

	err = reader.skip(int(sessionLength))
	if err != nil {
		return ClientHello{}, err
	}

	cipherSuites, err := parseCipherSuites(&reader)
	if err != nil {
		return ClientHello{}, err
	}

	compressionLength, err := reader.u8()
	if err != nil {
		return ClientHello{}, err
	}

	err = reader.skip(int(compressionLength))
	if err != nil {
		return ClientHello{}, err
	}

	extensions, err := parseClientHelloExtensions(&reader)
	if err != nil {
		return ClientHello{}, err
	}

	observed := ClientHello{CipherSuites: cipherSuites}

	err = applyClientHelloExtensions(&observed, extensions)
	if err != nil {
		return ClientHello{}, err
	}

	return observed, nil
}

func parseCipherSuites(reader *byteReader) ([]string, error) {
	cipherLength, err := reader.u16()
	if err != nil || cipherLength%uint16Size != 0 {
		return nil, errInvalidClientHelloCipherSuites
	}

	cipherSuites := make([]string, 0, cipherLength/uint16Size)
	for range cipherLength / uint16Size {
		cipher, err := reader.u16()
		if err != nil {
			return nil, err
		}

		cipherSuites = append(cipherSuites, normalizeCipherSuite(cipher))
	}

	return cipherSuites, nil
}

func parseClientHelloExtensions(reader *byteReader) ([]byte, error) {
	extensionsLength, err := reader.u16()
	if err != nil {
		return nil, err
	}

	return reader.bytes(int(extensionsLength))
}

func applyClientHelloExtensions(observed *ClientHello, extensions []byte) error {
	reader := byteReader{data: extensions}
	for reader.remaining() > 0 {
		id, err := reader.u16()
		if err != nil {
			return err
		}

		length, err := reader.u16()
		if err != nil {
			return err
		}

		value, err := reader.bytes(int(length))
		if err != nil {
			return err
		}

		observed.Extensions = append(observed.Extensions, normalizeTLSExtension(id))

		err = parseClientHelloExtension(observed, id, value)
		if err != nil {
			return fmt.Errorf("parse TLS extension %d: %w", id, err)
		}
	}

	return nil
}

func parseClientHelloExtension(observed *ClientHello, id uint16, value []byte) error {
	var err error

	switch id {
	case extSupportedGroups:
		observed.SupportedGroups, err = parseU16List(value, normalizeCurve)
	case extSignatureAlgorithms:
		observed.SignatureAlgorithms, err = parseU16List(value, normalizeSignature)
	case extALPN:
		observed.ALPN, err = parseALPN(value)
	case extSupportedVersions:
		observed.SupportedVersions, err = parseSupportedVersions(value)
	case extKeyShare:
		observed.KeyShares, err = parseKeyShares(value)
	}

	return err
}

func clientHelloBody(records []byte) ([]byte, error) {
	for offset := 0; offset+handshakeRecordHeaderSize <= len(records); {
		if records[offset] != handshakeRecordType {
			length := int(binary.BigEndian.Uint16(records[offset+3 : offset+5]))
			offset += handshakeRecordHeaderSize + length

			continue
		}

		length := int(binary.BigEndian.Uint16(records[offset+3 : offset+handshakeRecordHeaderSize]))
		if offset+handshakeRecordHeaderSize+length > len(records) {
			return nil, errTruncatedTLSHandshakeRecord
		}

		handshake := records[offset+handshakeRecordHeaderSize : offset+handshakeRecordHeaderSize+length]
		for inner := 0; inner+handshakeMessageHeaderSize <= len(handshake); {
			typ := handshake[inner]

			messageLength := int(handshake[inner+1])<<16 | int(handshake[inner+2])<<8 | int(handshake[inner+3])
			if inner+handshakeMessageHeaderSize+messageLength > len(handshake) {
				break
			}

			if typ == clientHelloMessageType {
				return handshake[inner+handshakeMessageHeaderSize : inner+handshakeMessageHeaderSize+messageLength], nil
			}

			inner += handshakeMessageHeaderSize + messageLength
		}

		offset += handshakeRecordHeaderSize + length
	}

	return nil, errClientHelloNotFound
}

type byteReader struct {
	data []byte
	off  int
}

func parseU16List(value []byte, normalize func(uint16) string) ([]string, error) {
	reader := byteReader{data: value}

	length, err := reader.u16()
	if err != nil || length%uint16Size != 0 {
		return nil, errInvalidUint16List
	}

	items := make([]string, 0, length/uint16Size)
	for range length / uint16Size {
		item, err := reader.u16()
		if err != nil {
			return nil, err
		}

		items = append(items, normalize(item))
	}

	return items, nil
}

func parseSupportedVersions(value []byte) ([]string, error) {
	reader := byteReader{data: value}

	length, err := reader.u8()
	if err != nil || length%uint16Size != 0 {
		return nil, errInvalidSupportedVersions
	}

	items := make([]string, 0, length/uint16Size)
	for range length / uint16Size {
		version, err := reader.u16()
		if err != nil {
			return nil, err
		}

		items = append(items, normalizeTLSVersion(version))
	}

	return items, nil
}

func parseALPN(value []byte) ([]string, error) {
	reader := byteReader{data: value}

	length, err := reader.u16()
	if err != nil {
		return nil, err
	}

	protocols, err := reader.bytes(int(length))
	if err != nil {
		return nil, err
	}

	items := []string{}

	reader = byteReader{data: protocols}
	for reader.remaining() > 0 {
		length, err := reader.u8()
		if err != nil {
			return nil, err
		}

		protocol, err := reader.bytes(int(length))
		if err != nil {
			return nil, err
		}

		items = append(items, string(protocol))
	}

	return items, nil
}

func parseKeyShares(value []byte) ([]KeyShare, error) {
	reader := byteReader{data: value}

	length, err := reader.u16()
	if err != nil {
		return nil, err
	}

	shares, err := reader.bytes(int(length))
	if err != nil {
		return nil, err
	}

	reader = byteReader{data: shares}
	items := []KeyShare{}

	for reader.remaining() > 0 {
		group, err := reader.u16()
		if err != nil {
			return nil, err
		}

		length, err := reader.u16()
		if err != nil {
			return nil, err
		}

		_, err = reader.bytes(int(length))
		if err != nil {
			return nil, err
		}

		items = append(items, KeyShare{Group: normalizeCurve(group), KeyExchangeLength: int(length)})
	}

	return items, nil
}

func normalizeCipherSuite(id uint16) string {
	if isGREASE(id) {
		return profileGoldenGREASE
	}

	return tls.CipherSuiteName(id)
}

func normalizeTLSExtension(id uint16) string {
	if isGREASE(id) {
		return profileGoldenGREASE
	}

	if name, ok := tlsExtensionNames[id]; ok {
		return name
	}

	return fmt.Sprintf("extension_%d", id)
}

func normalizeTLSVersion(version uint16) string {
	if isGREASE(version) {
		return profileGoldenGREASE
	}

	switch version {
	case tls.VersionTLS13:
		return "TLS1.3"
	case tls.VersionTLS12:
		return "TLS1.2"
	default:
		return fmt.Sprintf("TLS_%04x", version)
	}
}

var curveNames = map[tls.CurveID]string{
	tls.X25519:    "X25519",
	tls.CurveP256: "P-256",
	tls.CurveP384: "P-384",
}

func normalizeCurve(curve uint16) string {
	if isGREASE(curve) {
		return profileGoldenGREASE
	}

	if name, ok := curveNames[tls.CurveID(curve)]; ok {
		return name
	}

	return fmt.Sprintf("curve_%d", curve)
}

func normalizeSignature(signature uint16) string {
	if name, ok := signatureNames[tls.SignatureScheme(signature)]; ok {
		return name
	}

	return fmt.Sprintf("signature_%d", signature)
}

func isGREASE(value uint16) bool {
	return value&0x0f0f == 0x0a0a && value>>8 == value&0xff
}

func (r *byteReader) u8() (uint8, error) {
	if r.remaining() < 1 {
		return 0, io.ErrUnexpectedEOF
	}

	value := r.data[r.off]
	r.off++

	return value, nil
}

func (r *byteReader) u16() (uint16, error) {
	if r.remaining() < uint16Size {
		return 0, io.ErrUnexpectedEOF
	}

	value := binary.BigEndian.Uint16(r.data[r.off : r.off+2])
	r.off += 2

	return value, nil
}

func (r *byteReader) bytes(length int) ([]byte, error) {
	if length < 0 || r.remaining() < length {
		return nil, io.ErrUnexpectedEOF
	}

	value := r.data[r.off : r.off+length]
	r.off += length

	return value, nil
}

func (r *byteReader) skip(length int) error {
	_, err := r.bytes(length)

	return err
}

func (r *byteReader) remaining() int { return len(r.data) - r.off }
