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

package helper

import (
	"bytes"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/spf13/cobra"
)

func withEnsure(t *testing.T, fn func(string, time.Duration) error) {
	t.Helper()
	previous := ensure
	ensure = fn
	t.Cleanup(func() {
		ensure = previous
	})
}

func TestEnsureSkipsWhenDisabled(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("helper autostart is Linux only")
	}
	called := false
	withEnsure(t, func(string, time.Duration) error {
		called = true
		return nil
	})
	cmd := &cobra.Command{}
	Ensure(cmd, &config.Config{})
	if called {
		t.Error("helper launched while daemon_autostart is false")
	}
}

func TestEnsureStarts(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("helper autostart is Linux only")
	}
	path := ""
	withEnsure(t, func(helperPath string, _ time.Duration) error {
		path = helperPath
		return nil
	})
	cmd := &cobra.Command{}
	cfg := &config.Config{
		DaemonAutostart: true,
	}
	Ensure(cmd, cfg)
	if path == "" {
		t.Error("helper was not launched")
	}
}

func TestEnsureWarns(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("helper autostart is Linux only")
	}
	withEnsure(t, func(string, time.Duration) error {
		return errors.New("no pkexec")
	})
	var output bytes.Buffer
	cmd := &cobra.Command{}
	cmd.SetErr(&output)
	cfg := &config.Config{
		DaemonAutostart: true,
	}
	Ensure(cmd, cfg)
	if !strings.Contains(output.String(), "helper autostart") {
		t.Errorf("output = %q", output.String())
	}
}
