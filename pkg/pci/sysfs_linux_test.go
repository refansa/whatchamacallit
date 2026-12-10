//go:build linux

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
	"os"
	"path/filepath"
	"testing"
)

func deviceFixture(t *testing.T, root, address string, values map[string]string) {
	t.Helper()
	dir := filepath.Join(root, address)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for name, value := range values {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReadSysfsDevice(t *testing.T) {
	root := t.TempDir()
	deviceFixture(t, root, "0000:00:14.0", map[string]string{
		"vendor": "0x1022\n",
		"device": "0x790e\n",
		"class":  "0x060100\n",
	})

	device, err := readSysfsDevice(root, "0000:00:14.0")
	if err != nil {
		t.Fatalf("readSysfsDevice: %v", err)
	}
	if device.VendorID != 0x1022 || device.DeviceID != 0x790e || device.Class != ISABridgeClass {
		t.Errorf("device = %+v", device)
	}
}

func TestReadSysfsDeviceRejectsMissingClass(t *testing.T) {
	root := t.TempDir()
	deviceFixture(t, root, "0000:00:01.0", map[string]string{
		"vendor": "0x8086\n",
		"device": "0x7a04\n",
	})

	if _, err := readSysfsDevice(root, "0000:00:01.0"); err == nil {
		t.Fatal("expected an error without a class file")
	}
}
