package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func CreateUniqueFilename(path string) (string, error) {
	ext := filepath.Ext(path)
	noExtFilename := strings.TrimSuffix(path, ext)
	var newPath string
	for i := 1; i < 100; i++ { // 100 attempts to find a unique name
		newPath = fmt.Sprintf("%s(%d)%s", noExtFilename, i, ext)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newPath, nil
		} else if err != nil {
			return "", fmt.Errorf("failed to check file existence for %s: %v", newPath, err)
		}
	}
	return "", fmt.Errorf("failed to create unique filename for %s", path)
}
