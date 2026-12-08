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

package sysinfo

import (
	"os"
	"testing"
)

func TestParseUptime(t *testing.T) {
	seconds, err := parseUptime("12345.67 98765.43\n")
	if err != nil {
		t.Fatalf("parseUptime returned %v", err)
	}
	if seconds != 12345 {
		t.Errorf("seconds = %d, want 12345", seconds)
	}
}

func TestParseUptimeRejectsEmptyInput(t *testing.T) {
	if _, err := parseUptime(" \n"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestGetUptimeMatchesProc(t *testing.T) {
	seconds, err := GetUptime()
	if err != nil {
		t.Fatalf("GetUptime returned %v", err)
	}
	content, err := os.ReadFile("/proc/uptime")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := parseUptime(string(content))
	if err != nil {
		t.Fatal(err)
	}
	difference := int64(seconds) - int64(expected)
	if difference < 0 {
		difference = -difference
	}
	if difference > 2 {
		t.Errorf("uptime %d differs from /proc/uptime %d by %d seconds", seconds, expected, difference)
	}
}
