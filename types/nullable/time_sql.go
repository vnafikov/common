package nullable

import (
	"database/sql"
	"database/sql/driver"
)

var (
	_ sql.Scanner   = (*Time)(nil)
	_ driver.Valuer = Time{}
)

func (t *Time) Scan(value any) error {
	t.reset()
	var nt sql.NullTime
	if err := nt.Scan(value); err != nil {
		return err
	}

	t.Time = nt.Time
	t.IsValid = nt.Valid
	return nil
}

func (t Time) Value() (driver.Value, error) {
	if !t.IsValid {
		return nil, nil
	}
	return t.Time, nil
}
