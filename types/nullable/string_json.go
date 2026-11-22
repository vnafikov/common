package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = String{}
	_ json.UnmarshalerFrom = (*String)(nil)
	_ json.MarshalerTo     = String{}
)

func (s String) IsZero() bool {
	return s.IsNull() && !s.IsExplicitNull()
}

func (s *String) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	s.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		s.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &s.String); err != nil {
		return err
	}

	s.IsValid = true
	return nil
}

func (s String) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !s.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, s.String)
}
