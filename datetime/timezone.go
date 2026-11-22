package datetime

import (
	"fmt"
	"os"
	"time"

	"github.com/vnafikov/common/num"
	"github.com/vnafikov/common/types/nullable"
)

const (
	timeZoneOffsetFormat = "%+d:%02d"

	envTZ = "TZ"
)

/*
InTimeZone возвращает временную метку с учётом часового пояса.

Если смещение от UTC null, то вернёт null.
Если временная метка в часовом поясе нулевое значение, то вернёт null.
Иначе вернёт в часовом поясе.
*/
func InTimeZone(t time.Time, offset nullable.Int) nullable.Time {
	if !offset.IsValid {
		return nullable.Time{}
	}

	var location *time.Location
	if offset.Int == 0 {
		location = time.UTC
	} else {
		location = time.FixedZone("", offset.Int)
	}
	t = t.In(location)
	return nullable.NewTime(t)
}

func FormatTimeZoneOffset(seconds int) string {
	hours := seconds / (60 * 60)
	minutes := (num.Abs(seconds) % (60 * 60)) / 60
	return fmt.Sprintf(timeZoneOffsetFormat, hours, minutes)
}

/*
SetTimeZoneEnv сбрасывает временную зону в UTC, если отсутствует переменная окружения TZ.

Проверяет наличие переменной окружения TZ.
Если её нет, то записывает туда пустую строку.
Пустая переменная окружения TZ сбрасывает временную зону в UTC, если она ещё не в кэше.
*/
func SetTimeZoneEnv() error {
	if _, ok := os.LookupEnv(envTZ); ok {
		return nil
	}

	if err := os.Setenv(envTZ, ""); err != nil {
		return fmt.Errorf("cannot set env %q: %w", envTZ, err)
	}
	return nil
}
