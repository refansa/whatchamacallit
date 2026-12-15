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
	"strings"
	"sync"
	"testing"
	"time"
)

const (
	parseCostLimit  = 50 * time.Millisecond
	knownVendor     = 0x8086
	knownVendorName = "Intel Corporation"
	knownAMD        = 0x1022
	knownAMDName    = "Advanced Micro Devices, Inc. [AMD]"
	knownDevice     = 0x790e
	knownDeviceName = "FCH LPC Bridge"
	classVendor     = 0x0601
	vendorFloor     = 2000
)

func resetActive() {
	activeOnce = sync.Once{}
	activeInfo = Info{}
	activeErr = nil
}

func TestEmbeddedNamesResolve(t *testing.T) {
	defer useCacheDir(t.TempDir())()
	info, err := resolve()
	if err != nil {
		t.Fatal(err)
	}
	if info.Source != sourceEmbedded {
		t.Fatalf("source = %q", info.Source)
	}
	if vendor, ok := info.Names.Vendor(knownVendor); !ok || vendor != knownVendorName {
		t.Errorf("vendor = %q/%v", vendor, ok)
	}
	if vendor, ok := info.Names.Vendor(knownAMD); !ok || vendor != knownAMDName {
		t.Errorf("amd = %q/%v", vendor, ok)
	}
	if device, ok := info.Names.Device(knownAMD, knownDevice); !ok || device != knownDeviceName {
		t.Errorf("device = %q/%v", device, ok)
	}
	if len(info.Names.vendors) < vendorFloor {
		t.Errorf("vendor count = %d", len(info.Names.vendors))
	}
}

func TestEmbeddedVersionMatchesConstant(t *testing.T) {
	defer useCacheDir(t.TempDir())()
	info, err := resolve()
	if err != nil {
		t.Fatal(err)
	}
	if info.Version != embeddedVersion {
		t.Fatalf("version = %q, constant %q", info.Version, embeddedVersion)
	}
	header := ""
	for _, line := range strings.Split(embeddedTable, "\n") {
		if strings.HasPrefix(line, versionPrefix) {
			header = strings.TrimSpace(strings.TrimPrefix(line, versionPrefix))
			break
		}
	}
	if header != embeddedVersion {
		t.Fatalf("header version = %q, constant %q", header, embeddedVersion)
	}
}

func TestEmbeddedTableHasNoClassEntries(t *testing.T) {
	defer useCacheDir(t.TempDir())()
	info, err := resolve()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := info.Names.Vendor(classVendor); ok {
		t.Error("class entries should not become vendors")
	}
}

func TestEmbeddedParseCost(t *testing.T) {
	start := time.Now()
	if _, err := loadEmbedded(); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed > parseCostLimit {
		t.Fatalf("parse took %s, limit %s", elapsed, parseCostLimit)
	}
}
