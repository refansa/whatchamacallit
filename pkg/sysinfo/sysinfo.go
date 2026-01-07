package sysinfo

import (
	"os"
	"runtime"
)

// SystemInfo holds basic information about the system.
type SystemInfo struct {
	OSPlatform string
	OSVersion  string
	Hostname   string
}

// GetSystemInfo retrieves basic system information.
func GetSystemInfo() (*SystemInfo, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	info := &SystemInfo{
		OSPlatform: runtime.GOOS,
		OSVersion:  GetOSVersion(),
		Hostname:   hostname,
	}

	return info, nil
}
