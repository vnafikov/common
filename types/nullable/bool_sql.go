package nullable

import (
	"database/sql"
	"database/sql/driver"
)

var (
	_ sql.Scanner   = (*Bool)(nil)
	_ driver.Valuer = Bool{}
)

func (b *Bool) Scan(value any) error {
	b.reset()
	var nb sql.NullBool
	if err := nb.Scan(value); err != nil {
		return err
	}

	b.Bool = nb.Bool
	b.IsValid = nb.Valid
	return nil
}

func (b Bool) Value() (driver.Value, error) {
	if !b.IsValid {
		return nil, nil
	}
	return b.Bool, nil
}
