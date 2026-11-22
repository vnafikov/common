package nullable

import (
	"database/sql"
	"database/sql/driver"
)

var (
	_ sql.Scanner   = (*String)(nil)
	_ driver.Valuer = String{}
)

func (s *String) Scan(value any) error {
	s.reset()
	var ns sql.NullString
	if err := ns.Scan(value); err != nil {
		return err
	}

	s.String = ns.String
	s.IsValid = ns.Valid
	return nil
}

func (s String) Value() (driver.Value, error) {
	if !s.IsValid {
		return nil, nil
	}
	return s.String, nil
}
