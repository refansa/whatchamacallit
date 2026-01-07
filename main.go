package main

import (
	"fmt"

	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

// VERSION is the current version of the application.
const VERSION = "v0.1.0-dev"

func main() {
	fmt.Println(sysinfo.GetSystemInfo())
}
