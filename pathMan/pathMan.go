package pathMan

// more things will be added as needed
import (
	"os"
	"path/filepath"
	"strings"
)

func UntruncateHomePath(path string) (string, error) {
	if !strings.HasPrefix(path, "~") {
		return path, nil
	}
	path = strings.TrimPrefix(path, "~")
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path), nil
}
