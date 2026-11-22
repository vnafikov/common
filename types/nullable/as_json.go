package nullable

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

var (
	_ isZeroer             = As[string]{}
	_ json.UnmarshalerFrom = (*As[string])(nil)
	_ json.MarshalerTo     = As[string]{}
)

func (as As[T]) IsZero() bool {
	return as.IsNull() && !as.IsExplicitNull()
}

func (as *As[T]) UnmarshalJSONFrom(decoder *jsontext.Decoder) error {
	as.reset()
	kind := decoder.PeekKind()
	if kind == 'n' {
		if err := decoder.SkipValue(); err != nil {
			return err
		}

		as.setExplicitNull()
		return nil
	}

	if err := json.UnmarshalDecode(decoder, &as.V); err != nil {
		return err
	}

	as.IsValid = true
	return nil
}

func (as As[T]) MarshalJSONTo(encoder *jsontext.Encoder) error {
	if !as.IsValid {
		return encoder.WriteToken(jsontext.Null)
	}
	return json.MarshalEncode(encoder, as.V)
}
