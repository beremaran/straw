package wiretest

import (
	"encoding/binary"
	"io"
)

type byteReader struct {
	data []byte
	off  int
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
