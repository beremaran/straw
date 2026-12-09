package wiretest

import (
	"encoding/binary"
)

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
