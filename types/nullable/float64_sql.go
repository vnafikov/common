package nullable

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"strconv"
)

var (
	_ sql.Scanner   = (*Float64)(nil)
	_ driver.Valuer = Float64{}
)

func (f *Float64) Scan(value any) error {
	f.reset()
	if value == nil {
		return nil
	}

	var err error
	switch value := value.(type) {
	case float64:
		f.Float64 = value
	case float32:
		f.Float64 = float64(value)
	case int64:
		f.Float64 = float64(value)
	case int32:
		f.Float64 = float64(value)
	case int16:
		f.Float64 = float64(value)
	case int8:
		f.Float64 = float64(value)
	case int:
		f.Float64 = float64(value)
	case string:
		f.Float64, err = strconv.ParseFloat(value, 64)
	case []byte:
		f.Float64, err = strconv.ParseFloat(string(value), 64)
	default:
		err = fmt.Errorf("cannot convert %+v to type float64", value)
	}
	f.IsValid = err == nil
	return err
}

func (f Float64) Value() (driver.Value, error) {
	if !f.IsValid {
		return nil, nil
	}
	return f.Float64, nil
}
