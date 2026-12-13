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

package dmi

import (
	"os"
	"path/filepath"
	"testing"
)

func readFixture(t *testing.T, name string) *Table {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("testdata", "dmi", name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	table, err := Parse(data)
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return table
}

func TestBoardManufacturer(t *testing.T) {
	tests := []struct {
		file     string
		vendor   string
		model    string
		revision string
	}{
		{
			"laptop.bin",
			"Laptop Boards Inc.",
			"LT-100",
			"Rev A",
		},
		{
			"desktop.bin",
			"Desktop Boards Ltd.",
			"DT-200",
			"Rev B",
		},
	}
	for _, test := range tests {
		table := readFixture(t, test.file)
		board, ok := table.Board()
		if !ok {
			t.Fatalf("%s has no board structure", test.file)
		}
		if board.Manufacturer != test.vendor || board.Model != test.model || board.Revision != test.revision {
			t.Errorf("%s board = %+v", test.file, board)
		}
	}
}

func TestAccessors(t *testing.T) {
	table := readFixture(t, "laptop.bin")

	bios, ok := table.BIOS()
	if !ok || bios.Vendor != "Laptop BIOS Vendor" || bios.Version != "1.2.3" {
		t.Errorf("BIOS = %+v, %v", bios, ok)
	}
	processor, ok := table.Processor()
	if !ok || processor.Socket != "BGA 1356" || processor.Manufacturer != "Intel" {
		t.Errorf("Processor = %+v, %v", processor, ok)
	}

	devices := table.MemoryDevices()
	if len(devices) != 2 {
		t.Fatalf("memory devices = %d, want 2", len(devices))
	}
	if devices[0].Locator != "DIMM 0" || devices[0].Manufacturer != "Micron" || devices[0].SizeMB != 8192 {
		t.Errorf("device 0 = %+v", devices[0])
	}
	if devices[1].PartNumber != "M471A1K43DB1-CWE" {
		t.Errorf("device 1 = %+v", devices[1])
	}
}

func TestMemoryFields(t *testing.T) {
	table := readFixture(t, "memory.bin")
	devices := table.MemoryDevices()
	if len(devices) != 4 {
		t.Fatalf("devices = %d, want 4", len(devices))
	}
	first := devices[0]
	if first.Type != 0x1A || first.TypeDetail != 0x0280 || first.Rank != 2 {
		t.Errorf("first = %+v", first)
	}
	if first.ConfiguredSpeed != 3200 || first.MaximumSpeed != 3200 {
		t.Errorf("speeds = %d/%d", first.ConfiguredSpeed, first.MaximumSpeed)
	}
	if first.MinimumVoltage != 1200 || first.ConfiguredVoltage != 1200 || first.MaximumVoltage != 1200 {
		t.Errorf("voltages = %d/%d/%d", first.MinimumVoltage, first.ConfiguredVoltage, first.MaximumVoltage)
	}
	if !first.Occupied() || devices[1].Occupied() {
		t.Errorf("occupancy = %v, %v", first.Occupied(), devices[1].Occupied())
	}
}

func TestMalformedStringIndex(t *testing.T) {
	data := []byte{
		2,
		0x0F,
		2,
		0,
		9,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		0,
		'O',
		'n',
		'l',
		'y',
		0,
		0,
	}
	table, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse returned %v", err)
	}
	board, ok := table.Board()
	if !ok {
		t.Fatal("board structure missing")
	}
	if board.Manufacturer != "" {
		t.Errorf("manufacturer = %q, want empty", board.Manufacturer)
	}
}

func TestMalformedStructureRecovery(t *testing.T) {
	const (
		physicalMemoryArrayType      = 16
		memoryArrayMappedAddressType = 19
		physicalMemoryArrayHandle    = 0x32
		mappedAddressHandle          = 0x33
	)
	table := readFixture(t, "ami-x79.bin")

	var array, mapped bool
	for _, structure := range table.Structures {
		switch {
		case structure.Type == physicalMemoryArrayType && structure.Handle == physicalMemoryArrayHandle:
			array = true
		case structure.Type == memoryArrayMappedAddressType && structure.Handle == mappedAddressHandle:
			mapped = true
		}
	}
	if !array || !mapped {
		t.Fatalf("structures = %d, array = %v, mapped = %v", len(table.Structures), array, mapped)
	}

	board, ok := table.Board()
	if !ok || board.Manufacturer == "" {
		t.Errorf("board = %+v, %v", board, ok)
	}
	bios, ok := table.BIOS()
	if !ok || bios.Version == "" {
		t.Errorf("BIOS = %+v, %v", bios, ok)
	}
	processor, ok := table.Processor()
	if !ok || processor.ExternalClock == 0 {
		t.Errorf("processor = %+v, %v", processor, ok)
	}
	devices := table.MemoryDevices()
	if len(devices) == 0 {
		t.Errorf("no memory devices")
	}
	t.Logf("board=%+v bios=%+v processor=%+v devices=%d", board, bios, processor, len(devices))
	for _, device := range devices {
		t.Logf("device=%+v", device)
	}
}

func TestTruncatedStream(t *testing.T) {
	if _, err := Parse([]byte{
		2,
		0x0F,
		2,
		0,
	}); err == nil {
		t.Fatal("expected a truncation error")
	}
}

func TestEntryPointVersion(t *testing.T) {
	if got := entryPointVersion([]byte("_SM3_")); got != "" {
		t.Errorf("short entry point version = %q, want empty", got)
	}
	entry := []byte("_SM3_")
	entry = append(entry, 0, 0x18, 3, 4)
	entry = append(entry, make([]byte, 8)...)
	if got := entryPointVersion(entry); got != "3.4" {
		t.Errorf("SM3 version = %q, want 3.4", got)
	}
}
