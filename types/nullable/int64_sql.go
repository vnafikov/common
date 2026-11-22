package nullable

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strconv"
)

var (
	_ sql.Scanner   = (*Int64)(nil)
	_ driver.Valuer = Int64{}
)

func (i *Int64) Scan(value any) error {
	i.reset()
	if value == nil {
		return nil
	}

	var err error
	switch value := value.(type) {
	case int64:
		i.Int64 = value
	case int32:
		i.Int64 = int64(value)
	case int16:
		i.Int64 = int64(value)
	case int8:
		i.Int64 = int64(value)
	case int:
		i.Int64 = int64(value)
	case string:
		i.Int64, err = strconv.ParseInt(value, 10, 64)
	case []byte:
		i.Int64, err = strconv.ParseInt(string(value), 10, 64)
	default:
		err = fmt.Errorf("cannot convert %+v to type int64", value)
	}
	i.IsValid = err == nil
	return err
}

func (i Int64) Value() (driver.Value, error) {
	if !i.IsValid {
		return nil, nil
	}
	return i.Int64, nil
}
