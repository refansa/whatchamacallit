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
	"strings"
	"testing"
)

const meminfoFixture = `MemTotal:       16384000 kB
MemFree:         4096000 kB
MemAvailable:    8192000 kB
Buffers:          512000 kB
Cached:          2048000 kB
SwapTotal:       2097152 kB
SwapFree:        1048576 kB
`

func TestParseMeminfo(t *testing.T) {
	memory, err := parseMeminfo(strings.NewReader(meminfoFixture))
	if err != nil {
		t.Fatalf("parseMeminfo returned %v", err)
	}
	if memory.Total != 16384000*bytesPerKiB {
		t.Errorf("total = %d", memory.Total)
	}
	if memory.Used != 8192000*bytesPerKiB {
		t.Errorf("used = %d", memory.Used)
	}
	if memory.Free != 4096000*bytesPerKiB {
		t.Errorf("free = %d", memory.Free)
	}
	if memory.Buffers != 512000*bytesPerKiB || memory.Cached != 2048000*bytesPerKiB {
		t.Errorf("buffers = %d, cached = %d", memory.Buffers, memory.Cached)
	}
	if !memory.BuffersKnown || !memory.CachedKnown {
		t.Error("buffers and cached should be known on Linux")
	}
	if memory.SwapTotal != 2097152*bytesPerKiB || memory.SwapUsed != 1048576*bytesPerKiB || !memory.SwapKnown {
		t.Errorf("swap total = %d, used = %d, known = %v", memory.SwapTotal, memory.SwapUsed, memory.SwapKnown)
	}
}

func TestParseMeminfoFallsBackWithoutAvailable(t *testing.T) {
	content := "MemTotal: 1024000 kB\nMemFree: 512000 kB\n"
	memory, err := parseMeminfo(strings.NewReader(content))
	if err != nil {
		t.Fatalf("parseMeminfo returned %v", err)
	}
	if memory.Used != 512000*bytesPerKiB {
		t.Errorf("used = %d", memory.Used)
	}
}

func TestParseMeminfoWithoutBuffers(t *testing.T) {
	content := "MemTotal: 1024000 kB\nMemFree: 512000 kB\n"
	memory, err := parseMeminfo(strings.NewReader(content))
	if err != nil {
		t.Fatalf("parseMeminfo returned %v", err)
	}
	if memory.Buffers != 0 || memory.Cached != 0 {
		t.Errorf("buffers = %d, cached = %d", memory.Buffers, memory.Cached)
	}
	if memory.Used != 512000*bytesPerKiB {
		t.Errorf("used = %d", memory.Used)
	}
}

func TestParseMeminfoRequiresTotal(t *testing.T) {
	if _, err := parseMeminfo(strings.NewReader("MemFree: 1 kB\n")); err == nil {
		t.Fatal("expected an error")
	}
}
