package binarycodec

import (
	"encoding/base64"
	"encoding/binary"
	"math"
	"time"
)

var (
	minUnixTime = time.Unix(math.MinInt64/int64(time.Second), 0).UTC()
	maxUnixTime = time.Unix(math.MaxInt64/int64(time.Second), 0).UTC()
)

type Writer struct {
	buffer []byte
}

func (w *Writer) WriteUint64(i uint64) {
	var b [SizeUint64]byte
	binary.BigEndian.PutUint64(b[:], i)
	w.buffer = append(w.buffer, b[:]...)
}

func (w *Writer) WriteInt(i int) {
	w.WriteUint64(uint64(i))
}

func (w *Writer) WriteInt64(i int64) {
	w.WriteUint64(uint64(i))
}

func (w *Writer) WriteFloat64(f float64) {
	w.WriteUint64(math.Float64bits(f))
}

func (w *Writer) WriteBool(b bool) {
	if b {
		w.buffer = append(w.buffer, 1)
		return
	}

	w.buffer = append(w.buffer, 0)
}

// WriteString записывает строку в бинарном формате. Максимальный размер строки 65 535 байт.
func (w *Writer) WriteString(s string) error {
	l := len(s)
	if l > math.MaxUint16 {
		return ErrOverflow
	}

	var sizeBuffer [SizeStringLen]byte
	binary.BigEndian.PutUint16(sizeBuffer[:], uint16(l))
	w.buffer = append(w.buffer, sizeBuffer[:]...)
	w.buffer = append(w.buffer, s...)
	return nil
}

func (w *Writer) WriteUnixTime(t time.Time) error {
	if t.Before(minUnixTime) || t.After(maxUnixTime) {
		return ErrInvalidUnixTimeRange
	}

	w.WriteInt64(t.UnixNano())
	return nil
}

func (w *Writer) Bytes() []byte {
	return w.buffer
}

func (w *Writer) Encode() string {
	return base64.RawURLEncoding.EncodeToString(w.buffer)
}

func NewWriter(capacity int) Writer {
	return Writer{buffer: make([]byte, 0, capacity)}
}
