package binarycodec

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"time"
)

type Reader struct {
	buffer   []byte
	position int
}

func (r *Reader) ReadUint64() (uint64, error) {
	b, err := r.read(SizeUint64)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(b), nil
}

func (r *Reader) read(size int) ([]byte, error) {
	if r.position+size > len(r.buffer) {
		return nil, io.ErrUnexpectedEOF
	}

	b := r.buffer[r.position : r.position+size]
	r.position += size
	return b, nil
}

func (r *Reader) ReadInt() (int, error) {
	u, err := r.ReadUint64()
	if err != nil {
		return 0, err
	}

	i := int64(u)
	if i < math.MinInt || i > math.MaxInt {
		return 0, fmt.Errorf("value %d is out of range for int", i)
	}
	return int(i), nil
}

func (r *Reader) ReadInt64() (int64, error) {
	i, err := r.ReadUint64()
	return int64(i), err
}

func (r *Reader) ReadFloat64() (float64, error) {
	i, err := r.ReadUint64()
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(i), nil
}

func (r *Reader) ReadBool() (bool, error) {
	b, err := r.read(SizeBool)
	if err != nil {
		return false, err
	}
	return b[0] == 1, nil
}

// ReadString читает строку из бинарного формата. Максимальный размер строки 65 535 байт.
func (r *Reader) ReadString() (string, error) {
	b, err := r.read(SizeStringLen)
	if err != nil {
		return "", err
	}

	size := int(binary.BigEndian.Uint16(b))
	b, err = r.read(size)
	return string(b), err
}

func (r *Reader) ReadUnixTime() (time.Time, error) {
	i, err := r.ReadInt64()
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(0, i).UTC(), nil
}

func NewReader(b []byte) Reader {
	return Reader{buffer: b}
}

func NewReaderFromEncoded(s string) (Reader, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	return Reader{buffer: b}, err
}
