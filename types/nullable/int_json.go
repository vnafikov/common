package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = Int{}
	_ json.UnmarshalerFrom = (*Int)(nil)
	_ json.MarshalerTo     = Int{}
)

func (i Int) IsZero() bool {
	return i.IsNull() && !i.IsExplicitNull()
}

func (i *Int) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	i.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		i.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &i.Int); err != nil {
		return err
	}

	i.IsValid = true
	return nil
}

func (i Int) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !i.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, i.Int)
}
