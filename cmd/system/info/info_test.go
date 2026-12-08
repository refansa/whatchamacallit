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

const testGiB uint64 = 1024 * 1024 * 1024

func fixedCollectors() []model.Collector {
	system := collect.NewSystem()
	system.OSName = func() string { return "Fedora Linux 45 (Workstation Edition)" }
	system.Kernel = func() string { return "Linux 6.8.0-45-generic" }
	system.Hostname = func() (string, error) { return "OFFICE-PC", nil }
	system.Uptime = func() (uint64, error) { return 90061, nil }
	system.Memory = func() (sysinfo.Memory, error) {
		return sysinfo.Memory{
			Total:        16 * testGiB,
			Used:         8 * testGiB,
			Free:         4 * testGiB,
			Buffers:      1 * testGiB,
			Cached:       3 * testGiB,
			BuffersKnown: true,
			CachedKnown:  true,
		}, nil
	}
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
	return []model.Collector{
		system,
		user,
		collect.NewAbout(),
	}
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
	want := `╭─ System: Operating System ────────────────────────╮
│  Name      Fedora Linux 45 (Workstation Edition)  │
│  Kernel    Linux 6.8.0-45-generic                 │
│  Hostname  OFFICE-PC                              │
│  Uptime    1 days, 1 hours, 1 minutes, 1 seconds  │
╰───────────────────────────────────────────────────╯

╭─ System: Memory ─────────────────╮
│  Used      8.00 GiB / 16.00 GiB  │
│  Buffers   1.00 GiB / 16.00 GiB  │
│  Cached    3.00 GiB / 16.00 GiB  │
│  Free      4.00 GiB / 16.00 GiB  │
╰──────────────────────────────────╯

╭─ System: Firmware ─────────╮
│  UEFI Boot            yes  │
│  Secure Boot          no   │
│  HVCI (Windows Only)  no   │
╰────────────────────────────╯

╭─ User ───────────────────────╮
│  Username        user        │
│  Display Name    user        │
│  User ID (UID)   1000        │
│  Group ID (GID)  1000        │
│  Home Directory  /home/user  │
╰──────────────────────────────╯

╭─ About ───────────────────────────────────────────────╮
│  Version  v0.1.0-dev                                  │
│  Author   Muhammad Refansa Ali Muzky                  │
│  Site     https://github.com/refansa/whatchamacallit  │
╰───────────────────────────────────────────────────────╯

╭─ About: License ─────────────────────────────────────────────────╮
│  Copyright  Copyright (c) 2026 Muhammad Refansa Ali Muzky        │
│  License    This software is distributed under the terms of MIT  │
│  Warranty   This program comes with ABSOLUTELY NO WARRANTY       │
╰──────────────────────────────────────────────────────────────────╯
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
	system.OSName = func() string { return "Fedora Linux 45" }
	system.Kernel = func() string { return "Linux 6.8.0" }
	system.Hostname = func() (string, error) { return "", errors.New("hostname unavailable") }
	system.Uptime = func() (uint64, error) { return 60, nil }
	system.Memory = func() (sysinfo.Memory, error) {
		return sysinfo.Memory{
			Total:        8 * testGiB,
			Used:         4 * testGiB,
			Free:         4 * testGiB,
			BuffersKnown: true,
			CachedKnown:  true,
		}, nil
	}
	system.UEFIBoot = func() bool { return false }
	system.SecureBoot = func() bool { return false }
	system.HVCI = func() bool { return false }

	out, errOut := execute(t, []model.Collector{
		system,
	})
	if !strings.Contains(errOut, "hostname unavailable") {
		t.Errorf("diagnostics = %q", errOut)
	}
	if !strings.Contains(out, "Kernel") {
		t.Errorf("remaining rows missing:\n%s", out)
	}
	if strings.Contains(out, "OFFICE-PC") {
		t.Errorf("failed field should be empty:\n%s", out)
	}
}
