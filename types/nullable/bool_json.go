package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = Bool{}
	_ json.UnmarshalerFrom = (*Bool)(nil)
	_ json.MarshalerTo     = Bool{}
)

func (b Bool) IsZero() bool {
	return b.IsNull() && !b.IsExplicitNull()
}

func (b *Bool) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	b.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		b.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &b.Bool); err != nil {
		return err
	}

	b.IsValid = true
	return nil
}

func (b Bool) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !b.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, b.Bool)
}
