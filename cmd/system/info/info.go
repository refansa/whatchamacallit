// MIT License
//
// Copyright (c) 2026 Muhammad Refansa Ali Muzky
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package info

import (
	"fmt"

	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/refansa/whatchamacallit/pkg/strings"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
	"github.com/spf13/cobra"
)

var shortMessage = "Getting system information"
var longMessage = `Getting System information (Operating system, hostname, user, etc.)`

var InfoCmd = &cobra.Command{
	Use:     "info",
	Short:   shortMessage,
	Long:    longMessage,
	Version: version.Version,
	Run:     run,
}

func run(cmd *cobra.Command, args []string) {
	systemInfo, err := sysinfo.GetSystemInfo()
	if err != nil {
		panic(err)
	}

	labelLength := 26
	fmt.Println("=== System ===")
	fmt.Printf("%s: %s\n", strings.RightPad("Operating System Platform", labelLength), systemInfo.OSPlatform)
	fmt.Printf("%s: %s\n", strings.RightPad("Operating System Version", labelLength), systemInfo.OSVersion)
	fmt.Printf("%s: %s\n", strings.RightPad("Machine Hostname", labelLength), systemInfo.Hostname)
	fmt.Println()
	fmt.Println("=== User ===")
	fmt.Printf("%s: %s\n", strings.RightPad("Username", labelLength), systemInfo.UserInfo.UserName)
	fmt.Printf("%s: %s\n", strings.RightPad("Display Name", labelLength), systemInfo.UserInfo.DisplayName)
	fmt.Printf("%s: %s\n", strings.RightPad("User ID (UID)", labelLength), systemInfo.UserInfo.UserID)
	fmt.Printf("%s: %s\n", strings.RightPad("Group ID (GID)", labelLength), systemInfo.UserInfo.GroupID)
	fmt.Printf("%s: %s\n", strings.RightPad("Home Directory", labelLength), systemInfo.UserInfo.HomeDirectory)
}
