package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

type fileName string

type attribute string

// GetDataDir returns the path to the "data" directory used to generate lists.
// Usage order:
// 1. The path that user set with the --datapath option
// 2. The default path "./data" (data directory in the current working directory)
func GetDataDir() string {
	if *dataPath != "" {
		fmt.Printf("Use domain list files in '%s' directory.\n", *dataPath)
		return *dataPath
	}

	return filepath.Join(".", "data")
}

// isEmpty checks if the rule that has been trimmed out spaces is empty
func isEmpty(s string) bool {
	return len(strings.TrimSpace(s)) == 0
}

// removeComment removes comments in the rule
func removeComment(line string) string {
	idx := strings.Index(line, "#")
	if idx == -1 {
		return line
	}
	return strings.TrimSpace(line[:idx])
}
