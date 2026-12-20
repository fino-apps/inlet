package nas

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var volumePattern = regexp.MustCompile("^/volume[0-9]+$")

func Shares(localRoot string) []string {
	if localRoot != "" {
		resolved, err := filepath.EvalSymlinks(localRoot)
		if err != nil || !filepath.IsAbs(resolved) {
			return nil
		}
		return []string{resolved}
	}

	volumes, _ := filepath.Glob("/volume[0-9]*")
	var paths []string
	for _, dir := range volumes {
		if !volumePattern.MatchString(dir) {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if entry.IsDir() && !strings.HasPrefix(entry.Name(), "@") && !strings.HasPrefix(entry.Name(), ".") {
				paths = append(paths, filepath.Join(dir, entry.Name()))
			}
		}
	}
	return paths
}
