package internal

import (
	"bufio"
	"os"
	"strings"
)

func LoadEnv(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Split at the first '=' only (preserves '=' inside values like base64 keys)
		key, val, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		val = strings.TrimSpace(val)

		// Remove surrounding single or double quotes if present
		val = strings.Trim(val, `"'`)

		if err := os.Setenv(key, val); err != nil {
			return err
		}
	}

	return scanner.Err()
}
