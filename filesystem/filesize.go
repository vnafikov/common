package filesystem

import "os"

func FileSize(root *os.Root, path string) (int64, error) {
	info, err := root.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
