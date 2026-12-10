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

package pci

import (
	"path/filepath"
	"testing"
)

func fixtureNames(t *testing.T) *Names {
	t.Helper()
	names, err := LoadNames(filepath.Join("testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestNamesLookup(t *testing.T) {
	names := fixtureNames(t)

	if vendor, ok := names.Vendor(0x1022); !ok || vendor != "Advanced Micro Devices, Inc. [AMD]" {
		t.Errorf("vendor = %q/%v", vendor, ok)
	}
	if device, ok := names.Device(0x1022, 0x790e); !ok || device != "FCH LPC Bridge" {
		t.Errorf("device = %q/%v", device, ok)
	}
	if device, ok := names.Device(0x8086, 0x7a04); !ok || device != "Raptor Lake LPC/eSPI Controller" {
		t.Errorf("device = %q/%v", device, ok)
	}
}

func TestNamesDoNotLeakClassSection(t *testing.T) {
	names := fixtureNames(t)

	if _, ok := names.Device(0x8086, 0x0601); ok {
		t.Error("class entries should not become devices")
	}
	if _, ok := names.Vendor(0x0601); ok {
		t.Error("class entries should not become vendors")
	}
}

func TestNamesUnknown(t *testing.T) {
	names := fixtureNames(t)

	if _, ok := names.Device(0x1022, 0x1234); ok {
		t.Error("unknown device should miss")
	}
	var missing *Names
	if _, ok := missing.Vendor(0x1022); ok {
		t.Error("nil table should miss")
	}
}

func TestLoadNamesMissingFile(t *testing.T) {
	if _, err := LoadNames(filepath.Join(t.TempDir(), "pci.ids")); err == nil {
		t.Fatal("expected an error")
	}
}
