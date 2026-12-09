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

//go:build linux

package privilege

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestEnsureAlreadyRunning(t *testing.T) {
	launched := false
	err := ensure("helper", "socket", func(string, string) error {
		launched = true
		return nil
	}, func() bool {
		return true
	}, time.Second)
	if err != nil {
		t.Fatalf("ensure returned %v", err)
	}
	if launched {
		t.Error("helper launched while already running")
	}
}

func TestEnsureLaunchesAndWaits(t *testing.T) {
	launched := false
	ready := false
	err := ensure("helper", "socket", func(helperPath, socket string) error {
		if helperPath != "helper" || socket != "socket" {
			t.Errorf("launch args = %q, %q", helperPath, socket)
		}
		launched = true
		ready = true
		return nil
	}, func() bool {
		return ready
	}, time.Second)
	if err != nil {
		t.Fatalf("ensure returned %v", err)
	}
	if !launched {
		t.Error("helper was not launched")
	}
}

func TestEnsureLaunchError(t *testing.T) {
	expected := errors.New("no pkexec")
	err := ensure("helper", "socket", func(string, string) error {
		return expected
	}, func() bool {
		return false
	}, time.Second)
	if !errors.Is(err, expected) {
		t.Fatalf("ensure error = %v", err)
	}
}

func TestEnsureTimeout(t *testing.T) {
	err := ensure("helper", "socket", func(string, string) error {
		return nil
	}, func() bool {
		return false
	}, time.Millisecond)
	if !errors.Is(err, ErrLaunchTimeout) {
		t.Fatalf("ensure error = %v", err)
	}
}

func TestHelperPath(t *testing.T) {
	path, err := HelperPath()
	if err != nil {
		t.Fatalf("HelperPath returned %v", err)
	}
	if filepath.Base(path) != "wha-helper" {
		t.Errorf("helper path = %q", path)
	}
}
