package imagetoavif

import (
	"errors"
	"fmt"
)

var (
	Err = errors.New("ffmpeg: image to avif error")

	ErrEmptyInputPath          = fmt.Errorf("%w: empty input path", Err)
	ErrNoOutputs               = fmt.Errorf("%w: no outputs", Err)
	ErrEmptyOutputPath         = fmt.Errorf("%w: empty output path", Err)
	ErrInvalidOutputDimensions = fmt.Errorf("%w: invalid output dimensions", Err)
	ErrInvalidTimeout          = fmt.Errorf("%w: invalid timeout", Err)

	ErrTimeout = fmt.Errorf("%w: timeout", Err)
	ErrCommand = fmt.Errorf("%w: command error", Err)
)
