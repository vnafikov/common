package nullable

import "time"

const (
	dateLayout = "02.01.2006"
	timeLayout = "15:04"
)

var (
	_ nullable         = Time{}
	_ explicitNullable = Time{}
)

type Time struct {
	Time           time.Time
	IsValid        bool
	isExplicitNull bool
}

func (t Time) IsNull() bool {
	return !t.IsValid
}

func (t Time) IsExplicitNull() bool {
	return !t.IsValid && t.isExplicitNull
}

func (t *Time) setExplicitNull() {
	t.IsValid = false
	t.isExplicitNull = true
}

func (t *Time) ResetExplicitNull() {
	t.isExplicitNull = false
}

func (t *Time) reset() {
	t.Time = time.Time{}
	t.IsValid = false
	t.isExplicitNull = false
}

func (t Time) DateString() String {
	if !t.IsValid {
		return String{}
	}
	return NewValidString(t.Time.Format(dateLayout))
}

func (t Time) TimeString() String {
	if !t.IsValid {
		return String{}
	}
	return NewValidString(t.Time.Format(timeLayout))
}

func NewTime(t time.Time) Time {
	if t.IsZero() {
		return Time{}
	}
	return Time{
		Time:    t,
		IsValid: true,
	}
}

func NewValidTime(t time.Time) Time {
	return Time{
		Time:    t,
		IsValid: true,
	}
}
