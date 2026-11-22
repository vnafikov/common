package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = Float64{}
	_ json.UnmarshalerFrom = (*Float64)(nil)
	_ json.MarshalerTo     = Float64{}
)

func (f Float64) IsZero() bool {
	return f.IsNull() && !f.IsExplicitNull()
}

func (f *Float64) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	f.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		f.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &f.Float64); err != nil {
		return err
	}

	f.IsValid = true
	return nil
}

func (f Float64) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !f.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, f.Float64)
}
