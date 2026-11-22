package filesystem

import (
	"errors"
	"fmt"
	"os"
)

func WithRoot(rootPath string, handle func(*os.Root) error) (err error) {
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return fmt.Errorf("%w %q: %w", ErrOpenRoot, rootPath, err)
	}
	defer func() {
		if e := root.Close(); e != nil {
			e = fmt.Errorf("%w %q: %w", ErrCloseRoot, rootPath, e)
			err = errors.Join(err, e)
		}
	}()

	return handle(root)
}
