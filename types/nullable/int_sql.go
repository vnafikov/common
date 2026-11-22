package nullable

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strconv"
)

var (
	_ sql.Scanner   = (*Int)(nil)
	_ driver.Valuer = Int{}
)

func (i *Int) Scan(value any) error {
	i.reset()
	if value == nil {
		return nil
	}

	var err error
	switch value := value.(type) {
	case int64:
		i.Int = int(value)
	case int32:
		i.Int = int(value)
	case int16:
		i.Int = int(value)
	case int8:
		i.Int = int(value)
	case int:
		i.Int = value
	case string:
		i.Int, err = strconv.Atoi(value)
	case []byte:
		i.Int, err = strconv.Atoi(string(value))
	default:
		err = fmt.Errorf("cannot convert %+v to type int", value)
	}
	i.IsValid = err == nil
	return err
}

func (i Int) Value() (driver.Value, error) {
	if !i.IsValid {
		return nil, nil
	}
	return i.Int, nil
}
