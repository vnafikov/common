package filesystem

import (
	"slices"
	"strings"
)

func CompactDirPaths(dirPaths []string) []string {
	slices.Sort(dirPaths)
	dirPaths = slices.Compact(dirPaths)
	paths := dirPaths[:0]
	for _, dirPath := range dirPaths {
		count := len(paths)
		if count > 0 && strings.HasPrefix(dirPath, paths[count-1]+"/") {
			paths = paths[:count-1]
		}
		paths = append(paths, dirPath)
	}
	return paths
}
