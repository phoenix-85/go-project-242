package pathsize

import (
	"fmt"
	"os"
	"strings"
)

var sizes = []string{"KB", "MB", "GB", "TB", "PB", "EB"}

func GetPathSize(path string, hidden bool) (int64, error) {
	fileInfo, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}

	if !fileInfo.IsDir() {
		return fileInfo.Size(), nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, err
	}

	var result int64
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return 0, err
		}
		if strings.HasPrefix(info.Name(), ".") && !hidden {
			continue
		}
		result += info.Size()
	}

	return result, nil
}

func FormatSize(size int64, human bool) string {
	if !human || size < 1024 {
		return fmt.Sprintf("%dB", size)
	}

	var m string
	f := float64(size)

	for i := 0; i < len(sizes) || f > 1024; i++ {
		m = sizes[i]
		f /= 1024
	}

	return fmt.Sprintf("%.1f%s", f, m)
}
