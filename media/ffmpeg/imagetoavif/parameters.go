package imagetoavif

import "time"

type Parameters struct {
	InputPath string
	Outputs   []Output
	Timeout   time.Duration
}

type Output struct {
	Width  int
	Height int
	Path   string
}
