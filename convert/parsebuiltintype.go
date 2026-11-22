package convert

import (
	"strconv"

	"github.com/vnafikov/common/datetime"
)

func ParseBuiltinTypeFromStrings(values []string, typeName string) []any {
	switch typeName {
	case "bool":
		return parseTypeFromStringsFunc(values, false, func(value string) (any, error) { return strconv.ParseBool(value) })
	case "int":
		return parseTypeFromStringsFunc(values, false, func(value string) (any, error) { return strconv.Atoi(value) })
	case "int64":
		return parseTypeFromStringsFunc(values, false, func(value string) (any, error) { return strconv.ParseInt(value, 10, 64) })
	case "float64":
		return parseTypeFromStringsFunc(values, false, func(value string) (any, error) { return strconv.ParseFloat(value, 64) })
	case "string":
		if len(values) == 0 {
			return nil
		}

		parsedValues := make([]any, len(values))
		for i := range values {
			parsedValues[i] = values[i]
		}
		return parsedValues
	case "time.Time":
		return parseTypeFromStringsFunc(values, false, func(value string) (any, error) { return datetime.Parse(value) })
	case "nullable.Bool", "nullable.As[bool]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return strconv.ParseBool(value) })
	case "nullable.Int", "nullable.As[int]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return strconv.Atoi(value) })
	case "nullable.Int64", "nullable.As[int64]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return strconv.ParseInt(value, 10, 64) })
	case "nullable.Float64", "nullable.As[float64]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return strconv.ParseFloat(value, 64) })
	case "nullable.String", "nullable.As[string]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return value, nil })
	case "nullable.Time", "nullable.As[time.Time]":
		return parseTypeFromStringsFunc(values, true, func(value string) (any, error) { return datetime.Parse(value) })
	}
	return nil
}

func parseTypeFromStringsFunc(values []string, isNullable bool, parse func(value string) (any, error)) []any {
	parsedValues := make([]any, 0, len(values))
	for _, value := range values {
		if value == "" {
			if isNullable {
				parsedValues = append(parsedValues, nil)
			}
			continue
		}

		parsedValue, err := parse(value)
		if err != nil {
			continue
		}

		parsedValues = append(parsedValues, parsedValue)
	}
	if len(parsedValues) == 0 {
		return nil
	}
	return parsedValues
}
