//go:build linux

package sysinfo

import (
	"bufio"
	"os"
	"strings"
)

// GetOSVersion retrieves the Linux OS version.
func GetOSVersion() string {
	file, err := os.Open("/etc/os-release")
	if err != nil {
		// Fallback for very old systems
		return "Linux (Unknown Distro)"
	}
	defer file.Close()

	// We'll store the values in a map
	info := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := parts[0]
			// Remove quotes from the value
			val := strings.Trim(parts[1], `"'`)
			info[key] = val
		}
	}

	// PRETTY_NAME is the standard for a human-readable string
	// e.g., "Ubuntu 22.04.3 LTS" or "Fedora Linux 39"
	if name, ok := info["PRETTY_NAME"]; ok {
		return name
	}

	return "Linux"
}
