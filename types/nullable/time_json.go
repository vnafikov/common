package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = Time{}
	_ json.UnmarshalerFrom = (*Time)(nil)
	_ json.MarshalerTo     = Time{}
)

func (t Time) IsZero() bool {
	return t.IsNull() && !t.IsExplicitNull()
}

func (t *Time) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	t.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		t.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &t.Time); err != nil {
		return err
	}

	t.IsValid = true
	return nil
}

func (t Time) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !t.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, t.Time)
}
