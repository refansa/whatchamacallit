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

func systemWith(hostname func() (string, error)) collect.System {
	c := collect.NewSystem()
	c.Platform = "linux"
	c.OSVersion = func() string { return "Fedora Linux 45" }
	c.Hostname = hostname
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

	frame := d.Tab("System").Frame("System")
	want := []string{
		"Operating System Platform",
		"Operating System Version",
		"Machine Hostname",
		"UEFI Boot",
		"Secure Boot",
		"HVCI (Windows Only)",
	}
	if len(frame.Labels) != len(want) {
		t.Fatalf("labels = %d, want %d", len(frame.Labels), len(want))
	}
	for i, name := range want {
		if frame.Labels[i].Name != name {
			t.Errorf("label %d = %q, want %q", i, frame.Labels[i].Name, name)
		}
	}
}

func TestSystemHostnameFailureMarksOneLabel(t *testing.T) {
	d := &model.Data{}
	err := systemWith(func() (string, error) { return "", errors.New("nope") }).Fill(context.Background(), d)
	if err == nil {
		t.Fatal("expected an error")
	}

	frame := d.Tab("System").Frame("System")
	var failed, known int
	for _, label := range frame.Labels {
		switch label.Value.State {
		case model.StateUnknown:
			failed++
			if label.Name != "Machine Hostname" {
				t.Errorf("unexpected failed label %q", label.Name)
			}
		case model.StateKnown:
			known++
		}
	}
	if failed != 1 {
		t.Errorf("failed labels = %d, want 1", failed)
	}
	if known != 5 {
		t.Errorf("known labels = %d, want 5", known)
	}
}

func TestUserFillsEveryLabel(t *testing.T) {
	c := collect.NewUser()
	c.Current = func() (*sysinfo.UserInfo, error) {
		return &sysinfo.UserInfo{UserName: "u", DisplayName: "U", UserID: "1", GroupID: "2", HomeDirectory: "/h"}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if got := len(d.Tab("User").Frame("User").Labels); got != 5 {
		t.Fatalf("labels = %d, want 5", got)
	}
}

func TestUserFailureMarksEveryLabel(t *testing.T) {
	c := collect.NewUser()
	c.Current = func() (*sysinfo.UserInfo, error) { return nil, errors.New("no user") }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err == nil {
		t.Fatal("expected an error")
	}

	for _, label := range d.Tab("User").Frame("User").Labels {
		if label.Value.State != model.StateUnknown {
			t.Errorf("%q state = %v, want unknown", label.Name, label.Value.State)
		}
	}
}
