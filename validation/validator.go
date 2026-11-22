package validation

type Error struct {
	Namespace string `json:"namespace"`
	Code      Code   `json:"code"`
	Payload   any    `json:"payload,omitzero"`
}

type Validator struct {
	Errors []Error `json:"errors"`
}

func (v *Validator) AddError(namespace string, code Code, payload any) {
	v.Errors = append(v.Errors, Error{
		Namespace: namespace,
		Code:      code,
		Payload:   payload,
	})
}

func (v Validator) HasErrors() bool {
	return len(v.Errors) > 0
}
