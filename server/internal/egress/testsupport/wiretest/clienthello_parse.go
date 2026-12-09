package wiretest

import (
	"fmt"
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
