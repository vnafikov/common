package binarycodec

import (
	"encoding/binary"
	"math"

	"github.com/vnafikov/common/types/nullable"
)

func (w *Writer) WriteNullableInt(i nullable.Int) {
	if !i.IsValid {
		w.WriteBool(false)
		return
	}

	w.WriteBool(true)
	w.WriteInt(i.Int)
}

func (w *Writer) WriteNullableInt64(i nullable.Int64) {
	if !i.IsValid {
		w.WriteBool(false)
		return
	}

	w.WriteBool(true)
	w.WriteInt64(i.Int64)
}

func (w *Writer) WriteNullableFloat64(f nullable.Float64) {
	if !f.IsValid {
		w.WriteBool(false)
		return
	}

	w.WriteBool(true)
	w.WriteFloat64(f.Float64)
}

func (w *Writer) WriteNullableBool(b nullable.Bool) {
	if !b.IsValid {
		w.WriteBool(false)
		return
	}

	w.WriteBool(true)
	w.WriteBool(b.Bool)
}

// WriteNullableString записывает null или строку в бинарном формате. Максимальный размер строки 65 535 байт.
func (w *Writer) WriteNullableString(s nullable.String) error {
	if !s.IsValid {
		w.WriteBool(false)
		return nil
	}

	l := len(s.String)
	if l > math.MaxUint16 {
		return ErrOverflow
	}

	w.WriteBool(true)
	var sizeBuffer [SizeStringLen]byte
	binary.BigEndian.PutUint16(sizeBuffer[:], uint16(l))
	w.buffer = append(w.buffer, sizeBuffer[:]...)
	w.buffer = append(w.buffer, s.String...)
	return nil
}

func (w *Writer) WriteNullableUnixTime(t nullable.Time) error {
	if !t.IsValid {
		w.WriteBool(false)
		return nil
	}

	if t.Time.Before(minUnixTime) || t.Time.After(maxUnixTime) {
		return ErrInvalidUnixTimeRange
	}

	w.WriteBool(true)
	w.WriteInt64(t.Time.UnixNano())
	return nil
}
