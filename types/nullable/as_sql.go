package nullable

import (
	"database/sql"
	"database/sql/driver"
)

var (
	_ sql.Scanner   = (*As[string])(nil)
	_ driver.Valuer = As[string]{}
)

func (as *As[T]) Scan(value any) error {
	as.reset()
	var n sql.Null[T]
	if err := n.Scan(value); err != nil {
		return err
	}

	as.V = n.V
	as.IsValid = n.Valid
	return nil
}

func (as As[T]) Value() (driver.Value, error) {
	if !as.IsValid {
		return nil, nil
	}
	return as.V, nil
}
