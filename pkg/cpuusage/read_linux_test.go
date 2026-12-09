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

package cpuusage

import "testing"

func TestParseStat(t *testing.T) {
	data := "cpu  100 0 50 1000 10 5 5 0 0 0\ncpu0 50 0 25 500 5 2 3 0 0 0\n"
	value, err := parseStat(data)
	if err != nil {
		t.Fatalf("parseStat returned %v", err)
	}
	if value.Busy != 160 {
		t.Errorf("busy = %d", value.Busy)
	}
	if value.Total != 1160 {
		t.Errorf("total = %d", value.Total)
	}
}

func TestParseStatMissingLine(t *testing.T) {
	if _, err := parseStat("intr 1 2 3\n"); err == nil {
		t.Error("expected an error")
	}
}

func TestParseStatShortLine(t *testing.T) {
	if _, err := parseStat("cpu 1 2\n"); err == nil {
		t.Error("expected an error")
	}
}
