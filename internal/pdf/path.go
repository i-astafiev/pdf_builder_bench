package pdf

import (
	"os"
	"os/exec"
)

func firstExecutable(candidates ...string) string {
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}

		if path, err := exec.LookPath(candidate); err == nil {
			return path
		}

		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}
