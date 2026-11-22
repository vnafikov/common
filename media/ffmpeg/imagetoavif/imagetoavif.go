package imagetoavif

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

const (
	defaultBinPath = "ffmpeg"

	globalArgsCount = 7
	outputArgsCount = 15
)

type ImageToAVIF struct {
	configuration Configuration
}

func (it *ImageToAVIF) Handle(ctx context.Context, parameters *Parameters) error {
	if err := it.Validate(parameters); err != nil {
		return err
	}
	return it.Transform(ctx, parameters)
}

func (*ImageToAVIF) Validate(parameters *Parameters) error {
	if parameters.InputPath == "" {
		return ErrEmptyInputPath
	}
	if len(parameters.Outputs) == 0 {
		return ErrNoOutputs
	}

	for _, output := range parameters.Outputs {
		if output.Path == "" {
			return ErrEmptyOutputPath
		}
		if output.Width <= 0 || output.Height <= 0 {
			return fmt.Errorf("%w: %dx%d (%s)", ErrInvalidOutputDimensions, output.Width, output.Height, output.Path)
		}
	}
	if parameters.Timeout <= 0 {
		return ErrInvalidTimeout
	}
	return nil
}

func (it *ImageToAVIF) Transform(ctx context.Context, parameters *Parameters) error {
	processCtx, processCancelCtx := context.WithTimeout(ctx, parameters.Timeout)
	defer processCancelCtx()

	stderr := new(bytes.Buffer)
	cmd := it.command(processCtx, stderr, parameters)
	if err := cmd.Run(); err != nil {
		if errors.Is(processCtx.Err(), context.DeadlineExceeded) {
			return fmt.Errorf("%w: %w", ErrTimeout, processCtx.Err())
		}
		return fmt.Errorf("%w: %w: %s", ErrCommand, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

/*
command возвращает готовую команду для запуска.

Пример:
ffmpeg -v error -y -i input.jpg
-filter_complex "[0:v]split=2[v0][v1];[v0]scale=100:100:force_original_aspect_ratio=increase,crop=100:100,setsar=1[v0out];[v1]scale=200:200:force_original_aspect_ratio=increase,crop=200:200,setsar=1[v1out]"
-map "[v0out]" -map_metadata -1 -map_chapters -1 -frames:v 1 -c:v libsvtav1 -crf 10 -preset 4 output0.avif
-map "[v1out]" -map_metadata -1 -map_chapters -1 -frames:v 1 -c:v libsvtav1 -crf 10 -preset 4 output1.avif
*/
func (it *ImageToAVIF) command(ctx context.Context, stderr io.Writer, parameters *Parameters) *exec.Cmd {
	args := it.commandArgs(parameters)
	cmd := exec.CommandContext(ctx, it.configuration.BinPath, args...)
	cmd.Stderr = stderr
	return cmd
}

func (it *ImageToAVIF) commandArgs(parameters *Parameters) []string {
	count := globalArgsCount + (outputArgsCount * len(parameters.Outputs))
	args := make([]string, 0, count)
	args = append(
		args,
		"-v", "error",
		"-y",
		"-i", parameters.InputPath,
		"-filter_complex", it.filterComplex(parameters.Outputs),
	)
	for i, output := range parameters.Outputs {
		args = append(
			args,
			"-map", it.outputLabel(i),
			"-map_metadata", "-1",
			"-map_chapters", "-1",
			"-frames:v", "1",
			"-c:v", "libsvtav1",
			"-crf", strconv.Itoa(it.configuration.CRF),
			"-preset", strconv.Itoa(it.configuration.Preset),
			output.Path,
		)
	}
	return args
}

func (it *ImageToAVIF) filterComplex(outputs []Output) string {
	var sb strings.Builder
	sb.WriteString("[0:v]split=")
	sb.WriteString(strconv.Itoa(len(outputs)))
	for i := range outputs {
		sb.WriteString(it.inputLabel(i))
	}
	sb.WriteByte(';')
	for i, output := range outputs {
		if i > 0 {
			sb.WriteByte(';')
		}
		sb.WriteString(it.inputLabel(i))
		sb.WriteString("scale=")
		dimensions := strconv.Itoa(output.Width) + ":" + strconv.Itoa(output.Height)
		sb.WriteString(dimensions)
		sb.WriteString(":force_original_aspect_ratio=increase,crop=")
		sb.WriteString(dimensions)
		sb.WriteString(",setsar=1")
		sb.WriteString(it.outputLabel(i))
	}
	return sb.String()
}

func (*ImageToAVIF) inputLabel(i int) string {
	return "[v" + strconv.Itoa(i) + "]"
}

func (*ImageToAVIF) outputLabel(i int) string {
	return "[v" + strconv.Itoa(i) + "out]"
}

func New(configuration Configuration) ImageToAVIF {
	if configuration.BinPath == "" {
		configuration.BinPath = defaultBinPath
	}
	return ImageToAVIF{configuration: configuration}
}
