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

package collect_test

import (
	"context"
	"errors"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

const gib uint64 = 1024 * 1024 * 1024

func systemWith(hostname func() (string, error)) collect.System {
	c := collect.NewSystem()
	c.OSName = func() string { return "Fedora Linux 45" }
	c.Kernel = func() string { return "Linux 6.8.0-45-generic" }
	c.Hostname = hostname
	c.Uptime = func() (uint64, error) { return 90061, nil }
	c.Memory = func() (sysinfo.Memory, error) {
		return sysinfo.Memory{
			Total:        16 * gib,
			Used:         8 * gib,
			Free:         4 * gib,
			Buffers:      1 * gib,
			Cached:       3 * gib,
			BuffersKnown: true,
			CachedKnown:  true,
		}, nil
	}
	c.UEFIBoot = func() bool { return true }
	c.SecureBoot = func() bool { return false }
	c.HVCI = func() bool { return false }
	return c
}

func TestSystemFillsEveryLabel(t *testing.T) {
	d := &model.Data{}
	if err := systemWith(func() (string, error) { return "host", nil }).Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}

	cases := []struct {
		frame string
		want  []string
	}{
		{
			"Operating System",
			[]string{
				"Name",
				"Kernel",
				"Hostname",
				"Uptime",
			},
		},
		{
			"Memory",
			[]string{
				"Used",
				"Buffers",
				"Cached",
				"Free",
			},
		},
		{
			"Firmware",
			[]string{
				"UEFI Boot",
				"Secure Boot",
				"HVCI (Windows Only)",
			},
		},
	}
	for _, test := range cases {
		frame := d.Tab("System").Frame(test.frame)
		if len(frame.Labels) != len(test.want) {
			t.Fatalf("%s labels = %d, want %d", test.frame, len(frame.Labels), len(test.want))
		}
		for i, name := range test.want {
			if frame.Labels[i].Name != name {
				t.Errorf("%s label %d = %q, want %q", test.frame, i, frame.Labels[i].Name, name)
			}
		}
	}
}

func TestSystemHostnameFailureMarksOneLabel(t *testing.T) {
	d := &model.Data{}
	err := systemWith(func() (string, error) { return "", errors.New("nope") }).Fill(context.Background(), d)
	if err == nil {
		t.Fatal("expected an error")
	}

	frame := d.Tab("System").Frame("Operating System")
	var failed int
	for _, label := range frame.Labels {
		if label.Value.State != model.StateKnown {
			failed++
			if label.Name != "Hostname" {
				t.Errorf("unexpected failed label %q", label.Name)
			}
		}
	}
	if failed != 1 {
		t.Errorf("failed labels = %d, want 1", failed)
	}
}
