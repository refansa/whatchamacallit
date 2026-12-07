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
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
	"github.com/spf13/cobra"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

func fixedCollectors() []model.Collector {
	system := collect.NewSystem()
	system.Platform = "linux"
	system.OSVersion = func() string { return "Fedora Linux 45 (Workstation Edition)" }
	system.Hostname = func() (string, error) { return "OFFICE-PC", nil }
	system.UEFIBoot = func() bool { return true }
	system.SecureBoot = func() bool { return false }
	system.HVCI = func() bool { return false }

	user := collect.NewUser()
	user.Current = func() (*sysinfo.UserInfo, error) {
		return &sysinfo.UserInfo{
			UserName:      "user",
			DisplayName:   "user",
			UserID:        "1000",
			GroupID:       "1000",
			HomeDirectory: "/home/user",
		}, nil
	}
	return []model.Collector{system, user}
}

func execute(t *testing.T, collectors []model.Collector) (string, string) {
	t.Helper()

	cmd := &cobra.Command{}
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)

	if err := runWith(cmd, collectors); err != nil {
		t.Fatalf("runWith returned %v", err)
	}
	return ansi.ReplaceAllString(out.String(), ""), errOut.String()
}

func TestRunRendersTheShippedLayout(t *testing.T) {
	want := `╭─ System ───────────────────────────────────────────────────────────╮
│  Operating System Platform  linux                                  │
│  Operating System Version   Fedora Linux 45 (Workstation Edition)  │
│  Machine Hostname           OFFICE-PC                              │
│  UEFI Boot                  yes                                    │
│  Secure Boot                no                                     │
│  HVCI (Windows Only)        no                                     │
╰────────────────────────────────────────────────────────────────────╯

╭─ User ───────────────────────╮
│  Username        user        │
│  Display Name    user        │
│  User ID (UID)   1000        │
│  Group ID (GID)  1000        │
│  Home Directory  /home/user  │
╰──────────────────────────────╯
`

	out, errOut := execute(t, fixedCollectors())
	if errOut != "" {
		t.Errorf("unexpected diagnostics: %q", errOut)
	}
	if out != want {
		t.Errorf("rendered layout changed:\n--- got ---\n%s\n--- want ---\n%s", out, want)
	}
}

func TestRunKeepsRenderingWhenACollectorFails(t *testing.T) {
	system := collect.NewSystem()
	system.Platform = "linux"
	system.OSVersion = func() string { return "Fedora Linux 45" }
	system.Hostname = func() (string, error) { return "", errors.New("hostname unavailable") }
	system.UEFIBoot = func() bool { return false }
	system.SecureBoot = func() bool { return false }
	system.HVCI = func() bool { return false }

	out, errOut := execute(t, []model.Collector{system})
	if !strings.Contains(errOut, "hostname unavailable") {
		t.Errorf("diagnostics = %q", errOut)
	}
	if !strings.Contains(out, "Operating System Version") {
		t.Errorf("remaining rows missing:\n%s", out)
	}
	if strings.Contains(out, "OFFICE-PC") {
		t.Errorf("failed field should be empty:\n%s", out)
	}
}
