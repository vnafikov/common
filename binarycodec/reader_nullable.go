package binarycodec

import "github.com/vnafikov/common/types/nullable"

func (r *Reader) ReadNullableInt() (nullable.Int, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.Int{}, err
	}

	i, err := r.ReadInt()
	if err != nil {
		return nullable.Int{}, err
	}
	return nullable.NewValidInt(i), nil
}

func (r *Reader) ReadNullableInt64() (nullable.Int64, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.Int64{}, err
	}

	i, err := r.ReadInt64()
	if err != nil {
		return nullable.Int64{}, err
	}
	return nullable.NewValidInt64(i), nil
}

func (r *Reader) ReadNullableFloat64() (nullable.Float64, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.Float64{}, err
	}

	f, err := r.ReadFloat64()
	if err != nil {
		return nullable.Float64{}, err
	}
	return nullable.NewValidFloat64(f), nil
}

func (r *Reader) ReadNullableBool() (nullable.Bool, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.Bool{}, err
	}

	b, err := r.ReadBool()
	if err != nil {
		return nullable.Bool{}, err
	}
	return nullable.NewValidBool(b), nil
}

func (r *Reader) ReadNullableString() (nullable.String, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.String{}, err
	}

	s, err := r.ReadString()
	if err != nil {
		return nullable.String{}, err
	}
	return nullable.NewValidString(s), nil
}

func (r *Reader) ReadNullableUnixTime() (nullable.Time, error) {
	isValid, err := r.ReadBool()
	if err != nil || !isValid {
		return nullable.Time{}, err
	}

	t, err := r.ReadUnixTime()
	if err != nil {
		return nullable.Time{}, err
	}
	return nullable.NewValidTime(t), nil
}
