package code

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var sizes = []string{"KB", "MB", "GB", "TB", "PB", "EB"}

func GetPathSize(path string, human, hidden, recursive bool) (string, error) {
	var result int64
	var iter func(path string) error

	iter = func(path string) error {
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}

		if !info.IsDir() {
			result += info.Size()
			return nil
		}

		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}

		for _, entry := range entries {
			name := entry.Name()

			if strings.HasPrefix(name, ".") && !hidden {
				continue
			}

			entryPath := filepath.Join(path, name)

			fi, err := os.Lstat(entryPath)
			if err != nil {
				return err
			}

			if fi.IsDir() {
				// Не заходим во вложенные директории без recursive.
				if !recursive {
					continue
				}

				if err := iter(entryPath); err != nil {
					return err
				}

				continue
			}

			result += fi.Size()
		}

		return nil
	}

	err := iter(path)
	return formatSize(result, human), err
}

func formatSize(size int64, human bool) string {
	if !human || size < 1024 {
		return fmt.Sprintf("%dB", size)
	}

	var m string
	f := float64(size)

	for i := 0; i < len(sizes) && f >= 1024; i++ {
		m = sizes[i]
		f /= 1024
	}

	return fmt.Sprintf("%.1f%s", f, m)
}
