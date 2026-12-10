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

package gpu

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/refansa/whatchamacallit/pkg/pci"
)

type fixtureTree struct {
	root string
	pci  string
}

func newFixture(t *testing.T) *fixtureTree {
	t.Helper()
	root := t.TempDir()
	devices := filepath.Join(root, "devices")
	if err := os.MkdirAll(devices, 0o750); err != nil {
		t.Fatal(err)
	}
	drm := filepath.Join(root, "drm")
	if err := os.MkdirAll(drm, 0o750); err != nil {
		t.Fatal(err)
	}
	return &fixtureTree{
		root: drm,
		pci:  devices,
	}
}

func (f *fixtureTree) card(t *testing.T, name, address string) {
	t.Helper()
	device := filepath.Join(f.pci, address)
	if err := os.MkdirAll(device, 0o750); err != nil {
		t.Fatal(err)
	}
	cardDir := filepath.Join(f.root, name)
	if err := os.MkdirAll(cardDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(device, filepath.Join(cardDir, deviceDir)); err != nil {
		t.Fatal(err)
	}
}

func (f *fixtureTree) cardWithoutDevice(t *testing.T, name string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(f.root, name), 0o750); err != nil {
		t.Fatal(err)
	}
}

func (f *fixtureTree) connector(t *testing.T, name, status string) {
	t.Helper()
	dir := filepath.Join(f.root, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, statusFile), []byte(status+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestDetectDRM(t *testing.T) {
	fixture := newFixture(t)
	fixture.card(t, "card0", "0000:00:02.0")
	fixture.card(t, "card1", "0000:01:00.0")
	fixture.cardWithoutDevice(t, "card2")
	fixture.connector(t, "card0-eDP-1", connectedState)
	fixture.connector(t, "card1-DP-1", "disconnected")

	adapters, err := detectDRM(fixture.root)
	if err != nil {
		t.Fatalf("detectDRM: %v", err)
	}
	if len(adapters) != 2 {
		t.Fatalf("adapters = %d, want 2", len(adapters))
	}
	if adapters[0].BusID != "0000:00:02.0" || adapters[1].BusID != "0000:01:00.0" {
		t.Errorf("bus ids = %q/%q", adapters[0].BusID, adapters[1].BusID)
	}
	if !adapters[0].Primary || adapters[1].Primary {
		t.Errorf("primary = %v/%v", adapters[0].Primary, adapters[1].Primary)
	}
	if adapters[0].Paths.DRM == "" || adapters[0].Paths.Device == "" {
		t.Errorf("paths = %+v", adapters[0].Paths)
	}
}

func TestDetectDRMNoConnectedDisplay(t *testing.T) {
	fixture := newFixture(t)
	fixture.card(t, "card0", "0000:00:02.0")

	adapters, err := detectDRM(fixture.root)
	if err != nil {
		t.Fatalf("detectDRM: %v", err)
	}
	finalized := finalize(adapters)
	if len(finalized) != 1 || !finalized[0].Primary {
		t.Errorf("adapters = %+v", finalized)
	}
}

func TestDetectDRMEmpty(t *testing.T) {
	fixture := newFixture(t)

	adapters, err := detectDRM(fixture.root)
	if err != nil {
		t.Fatalf("detectDRM: %v", err)
	}
	if len(adapters) != 0 {
		t.Errorf("adapters = %+v", adapters)
	}
}

func TestDisplayAdaptersFiltersByClass(t *testing.T) {
	devices := []pci.Device{
		{
			Address:  "0000:00:02.0",
			VendorID: 0x8086,
			DeviceID: 0x5917,
			Class:    pci.DisplayControllerClass,
		},
		{
			Address:  "0000:00:1f.0",
			VendorID: 0x8086,
			DeviceID: 0x9d4e,
			Class:    pci.ISABridgeClass,
		},
		{
			Address:  "0000:01:00.0",
			VendorID: 0x10de,
			DeviceID: 0x2484,
			Class:    pci.DisplayControllerClass,
		},
	}

	adapters := finalize(displayAdapters(devices))
	if len(adapters) != 2 {
		t.Fatalf("adapters = %d, want 2", len(adapters))
	}
	if adapters[0].Index != 0 || adapters[1].Index != 1 {
		t.Errorf("indexes = %d/%d", adapters[0].Index, adapters[1].Index)
	}
	if !adapters[0].Primary {
		t.Error("the first adapter should be primary when none is attached")
	}
	if adapters[1].Paths.InstanceID != "0000:01:00.0" {
		t.Errorf("instance id = %q", adapters[1].Paths.InstanceID)
	}
}

func (f *fixtureTree) file(t *testing.T, name, content string) {
	t.Helper()
	device := filepath.Join(f.pci, "0000:00:02.0")
	if err := os.MkdirAll(device, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(device, name), []byte(content+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSysfsEnrich(t *testing.T) {
	fixture := newFixture(t)
	fixture.file(t, vendorFile, "0x10de")
	fixture.file(t, deviceFile, "0x2484")
	fixture.file(t, vbiosFile, "86.04.3B.40.4E")
	fixture.file(t, currentSpeedFile, "8.0 GT/s PCIe")
	fixture.file(t, currentWidthFile, "16")
	fixture.file(t, maxSpeedFile, "16.0 GT/s PCIe")
	fixture.file(t, maxWidthFile, "16")
	fixture.file(t, vramUsedFile, strconv.Itoa(2*1024*1024*1024))
	fixture.file(t, vramTotalFile, strconv.Itoa(8*1024*1024*1024))

	driverDir := filepath.Join(fixture.pci, "drivers", "nvidia")
	if err := os.MkdirAll(driverDir, 0o750); err != nil {
		t.Fatal(err)
	}
	device := filepath.Join(fixture.pci, "0000:00:02.0")
	if err := os.Symlink(driverDir, filepath.Join(device, driverLink)); err != nil {
		t.Fatal(err)
	}

	adapter := Adapter{}
	sysfsEnrich(&adapter, device)
	if adapter.VendorID != 0x10de || adapter.DeviceID != 0x2484 {
		t.Errorf("ids = %#x/%#x", adapter.VendorID, adapter.DeviceID)
	}
	if adapter.Driver != "nvidia" || adapter.DriverKind != KindNvidia {
		t.Errorf("driver = %q/%v", adapter.Driver, adapter.DriverKind)
	}
	if adapter.VBIOS != "86.04.3B.40.4E" {
		t.Errorf("vbios = %q", adapter.VBIOS)
	}
	text, ok := adapter.Link.Text()
	if !ok || text != "PCIe Gen3x16 (current) / Gen4x16 (max)" {
		t.Errorf("link = %q/%v", text, ok)
	}
	if memory, ok := adapter.VRAM.Text(); !ok || memory != "2048 MiB / 8192 MiB" {
		t.Errorf("memory = %q/%v", memory, ok)
	}
}

func TestSysfsEnrichWithoutOptionalFiles(t *testing.T) {
	fixture := newFixture(t)
	device := filepath.Join(fixture.pci, "0000:00:02.0")
	if err := os.MkdirAll(device, 0o750); err != nil {
		t.Fatal(err)
	}
	adapter := Adapter{}
	sysfsEnrich(&adapter, device)
	if adapter.VendorID != 0 || adapter.Driver != "" {
		t.Errorf("adapter = %+v", adapter)
	}
	if _, ok := adapter.Link.Text(); ok {
		t.Error("an empty link should not report text")
	}
	if _, ok := adapter.VRAM.Text(); ok {
		t.Error("empty memory should not report text")
	}
}

func TestParseVBIOS(t *testing.T) {
	output := []byte("86.04.3B.40.4E\n")
	if got := parseVBIOS(output); got != "86.04.3B.40.4E" {
		t.Errorf("vbios = %q", got)
	}
	if got := parseVBIOS(nil); got != "" {
		t.Errorf("empty output = %q", got)
	}
}
