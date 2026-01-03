package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

func findWakatimeCli() (string, error) {
	path, err := exec.LookPath("wakatime-cli")
	if err != nil {
		if path != "" {
			return path, nil
		}
	}

	// now look under <USER_HOME> - .wakatime - wakatime-cli-<PLATFORM>

	home_dir, err := os.UserHomeDir()
	if err != nil {
		fmt.Errorf("error getting user home dir: %s", err.Error())
	}

	base_dir := filepath.Join(home_dir, ".wakatime")

	pattern := `^wakatime-cli.*$`

	files, err := os.ReadDir(base_dir)
	if err != nil {
		return "", fmt.Errorf("error reading dir %s: %w", base_dir, err)
	}

	re := regexp.MustCompile(pattern)
	for _, file := range files {
		if file.IsDir() {
			continue
		}
		if re.MatchString(file.Name()) {
			return filepath.Join(base_dir, file.Name()), nil
		}
	}

	return "", fmt.Errorf("wakatime-cli not found in PATH or %s", base_dir)

}
