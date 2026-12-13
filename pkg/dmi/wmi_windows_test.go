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

//go:build windows

package dmi

import (
	"os"
	"testing"
)

func requireWMI(t *testing.T) {
	t.Helper()
	if os.Getenv("WMI_INTEGRATION") == "" {
		t.Skip("set WMI_INTEGRATION=1 to run WMI integration tests")
	}
}

func TestWMIFallbackBoard(t *testing.T) {
	requireWMI(t)
	board, ok := FallbackBoard()
	if !ok || board.Manufacturer == "" {
		t.Fatalf("board = %+v, %v", board, ok)
	}
	t.Logf("board = %+v", board)
}

func TestWMIFallbackBIOS(t *testing.T) {
	requireWMI(t)
	bios, ok := FallbackBIOS()
	if !ok || bios.Version == "" {
		t.Fatalf("BIOS = %+v, %v", bios, ok)
	}
	t.Logf("BIOS = %+v", bios)
}

func TestWMIFallbackMemory(t *testing.T) {
	requireWMI(t)
	devices, ok := FallbackMemory()
	if !ok || len(devices) == 0 {
		t.Fatalf("devices = %d, %v", len(devices), ok)
	}
	for _, device := range devices {
		t.Logf("device = %+v", device)
	}
}
