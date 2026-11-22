package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = Int64{}
	_ json.UnmarshalerFrom = (*Int64)(nil)
	_ json.MarshalerTo     = Int64{}
)

func (i Int64) IsZero() bool {
	return i.IsNull() && !i.IsExplicitNull()
}

func (i *Int64) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	i.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		i.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &i.Int64); err != nil {
		return err
	}

	i.IsValid = true
	return nil
}

func (i Int64) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !i.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, i.Int64)
}
