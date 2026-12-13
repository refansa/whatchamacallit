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

package collect_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/dmi"
	"github.com/refansa/whatchamacallit/pkg/efi"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

func fixtureTable(t *testing.T) *dmi.Table {
	t.Helper()

	data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "dmi", "testdata", "dmi", "laptop.bin"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := dmi.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func testMotherboard(table *dmi.Table, err error) collect.Motherboard {
	c := collect.NewMotherboard()
	c.Read = func() (*dmi.Table, error) { return table, err }
	c.FallbackBoard = func() (dmi.Board, bool) { return dmi.Board{}, false }
	c.FallbackBIOS = func() (dmi.BIOS, bool) { return dmi.BIOS{}, false }
	c.Devices = func() ([]pci.Device, error) { return nil, nil }
	c.Names = func() (*pci.Names, error) { return nil, pci.ErrNamesUnavailable }
	c.EFIKey = func(context.Context) (efi.Key, error) { return efi.Key{}, nil }
	return c
}

func TestMotherboardFillsBoardAndBIOS(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	board := d.Tab("Motherboard").Frame("Motherboard")
	want := map[string]string{
		"Manufacturer": "Laptop Boards Inc.",
		"Model":        "LT-100",
		"Revision":     "Rev A",
	}
	for _, label := range board.Labels {
		if value, ok := want[label.Name]; ok && label.Value.Text != value {
			t.Errorf("%s = %q, want %q", label.Name, label.Value.Text, value)
		}
	}
	bios := d.Tab("Motherboard").Frame("BIOS")
	wantBIOS := map[string]string{
		"Brand":   "Laptop BIOS Vendor",
		"Version": "1.2.3",
		"Date":    "01/02/2026",
	}
	for _, label := range bios.Labels {
		if value, ok := wantBIOS[label.Name]; ok && label.Value.Text != value {
			t.Errorf("BIOS %s = %q, want %q", label.Name, label.Value.Text, value)
		}
	}
}

func TestMotherboardSkipsFallbackWhenTableFills(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	called := false
	c.FallbackBoard = func() (dmi.Board, bool) {
		called = true
		return dmi.Board{}, false
	}
	c.FallbackBIOS = func() (dmi.BIOS, bool) {
		called = true
		return dmi.BIOS{}, false
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if called {
		t.Error("fallback ran with a complete table")
	}
}

func TestMotherboardFallsBack(t *testing.T) {
	c := testMotherboard(nil, errors.New("permission denied"))
	c.FallbackBoard = func() (dmi.Board, bool) {
		return dmi.Board{
			Manufacturer: "Dell Inc.",
			Model:        "0K1VK7",
			Revision:     "A00",
		}, true
	}
	c.FallbackBIOS = func() (dmi.BIOS, bool) {
		return dmi.BIOS{
			Vendor:  "Dell BIOS",
			Version: "1.0",
			Date:    "01/01/2026",
		}, true
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	board := d.Tab("Motherboard").Frame("Motherboard")
	if board.Labels[0].Value.Text != "Dell Inc." || board.Labels[1].Value.Text != "0K1VK7" {
		t.Errorf("board = %+v", board.Labels)
	}
	if got := d.Tab("Motherboard").Frame("BIOS").Labels[0].Value.Text; got != "Dell BIOS" {
		t.Errorf("BIOS brand = %q", got)
	}
}

func TestMotherboardEmptyRevisionRendersBlank(t *testing.T) {
	table := fixtureTable(t)
	structure := table.Structures[1]
	structure.Strings = []string{
		structure.Strings[0],
		structure.Strings[1],
		"",
		structure.Strings[3],
	}
	table.Structures[1] = structure
	c := testMotherboard(table, nil)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	revision := d.Tab("Motherboard").Frame("Motherboard").Labels[2]
	if revision.Value.Text != "" || revision.Value.State != model.StateKnown {
		t.Errorf("revision = %+v", revision)
	}
}

func TestBIOSVersionDateAndROM(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "dmi", "testdata", "dmi", "bios_rom32.bin"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := dmi.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	table.Version = "3.2"
	c := testMotherboard(table, nil)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]string{}
	for _, label := range d.Tab("Motherboard").Frame("BIOS").Labels {
		values[label.Name] = label.Value.Text
	}
	if values["Version"] != "7.10" || values["Date"] != "01/02/2026" || values["ROM Size"] != "32 MB" {
		t.Errorf("BIOS values = %v", values)
	}
}

func TestBIOSMalformedDateKeepsRaw(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "pkg", "dmi", "testdata", "dmi", "bios_malformed.bin"))
	if err != nil {
		t.Fatal(err)
	}
	table, err := dmi.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	table.Version = "2.8"
	c := testMotherboard(table, nil)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := map[string]model.Value{}
	for _, label := range d.Tab("Motherboard").Frame("BIOS").Labels {
		values[label.Name] = label.Value
	}
	if values["Date"].Text != "13/45/2026" || values["Date"].Detail == "" {
		t.Errorf("date = %+v", values["Date"])
	}
	if values["ROM Size"].Text != "16384 KB" {
		t.Errorf("ROM size = %q", values["ROM Size"].Text)
	}
}

func TestMotherboardHelperUnavailableLeavesFieldsUnavailable(t *testing.T) {
	names, err := pci.LoadNames(filepath.Join("..", "..", "pkg", "pci", "testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	c := testMotherboard(nil, fmt.Errorf("%w: %w", dmi.ErrHelperUnavailable, errors.New("dial: no such file")))
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{}, efi.ErrToolUnavailable
	}
	c.Devices = func() ([]pci.Device, error) {
		return []pci.Device{
			{
				Address:  "0000:00:14.0",
				VendorID: 0x1022,
				DeviceID: 0x790e,
				Class:    0x060100,
			},
		}, nil
	}
	c.Names = func() (*pci.Names, error) { return names, nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	for _, frame := range d.Tab("Motherboard").Frames {
		if frame.Name == "Chipset" {
			continue
		}
		if len(frame.Labels) == 0 {
			t.Fatalf("%s has no labels", frame.Name)
		}
		for _, label := range frame.Labels {
			if label.Value.State != model.StateUnavailable {
				t.Errorf("%s/%s state = %v", frame.Name, label.Name, label.Value.State)
			}
		}
	}
	chipset := d.Tab("Motherboard").Frame("Chipset")
	if chipset.Labels[0].Value.Text != "Advanced Micro Devices, Inc. [AMD]" {
		t.Errorf("chipset vendor = %q", chipset.Labels[0].Value.Text)
	}
}

func TestMotherboardChipsetNames(t *testing.T) {
	names, err := pci.LoadNames(filepath.Join("..", "..", "pkg", "pci", "testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	devices := []pci.Device{
		{
			Address:  "0000:00:01.0",
			VendorID: 0x10de,
			DeviceID: 0x2484,
			Class:    0x030000,
		},
		{
			Address:  "0000:00:14.0",
			VendorID: 0x1022,
			DeviceID: 0x790e,
			Class:    0x060100,
		},
	}
	c := testMotherboard(fixtureTable(t), nil)
	c.Devices = func() ([]pci.Device, error) { return devices, nil }
	c.Names = func() (*pci.Names, error) { return names, nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	chipset := map[string]model.Value{}
	for _, label := range d.Tab("Motherboard").Frame("Chipset").Labels {
		chipset[label.Name] = label.Value
	}
	if chipset["Vendor"].Text != "Advanced Micro Devices, Inc. [AMD]" {
		t.Errorf("vendor = %q", chipset["Vendor"].Text)
	}
	if chipset["Model"].Text != "FCH LPC Bridge" {
		t.Errorf("model = %q", chipset["Model"].Text)
	}
}

func TestMotherboardChipsetUsesDeviceName(t *testing.T) {
	devices := []pci.Device{
		{
			Address:  "0000:00:1f.0",
			Name:     "LPC Controller",
			VendorID: 0x8086,
			DeviceID: 0x1c5c,
			Class:    0x060100,
		},
	}
	c := testMotherboard(fixtureTable(t), nil)
	c.Devices = func() ([]pci.Device, error) {
		return devices, nil
	}
	c.Names = func() (*pci.Names, error) {
		return nil, pci.ErrNamesUnavailable
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	chipset := map[string]model.Value{}
	for _, label := range d.Tab("Motherboard").Frame("Chipset").Labels {
		chipset[label.Name] = label.Value
	}
	if chipset["Vendor"].Text != "Intel" {
		t.Errorf("vendor = %q", chipset["Vendor"].Text)
	}
	if chipset["Model"].Text != "LPC Controller" {
		t.Errorf("model = %q", chipset["Model"].Text)
	}
}

func TestMotherboardChipsetUnknownDeviceKeepsHex(t *testing.T) {
	names, err := pci.LoadNames(filepath.Join("..", "..", "pkg", "pci", "testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	c := testMotherboard(fixtureTable(t), nil)
	c.Devices = func() ([]pci.Device, error) {
		return []pci.Device{
			{
				Address:  "0000:00:14.0",
				VendorID: 0x1022,
				DeviceID: 0x9999,
				Class:    0x060100,
			},
		}, nil
	}
	c.Names = func() (*pci.Names, error) { return names, nil }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	chipset := d.Tab("Motherboard").Frame("Chipset")
	if chipset.Labels[1].Value.Text != "1022:9999" {
		t.Errorf("model = %q", chipset.Labels[1].Value.Text)
	}
}

func TestMotherboardChipsetUnavailableWhenDisabled(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.Devices = func() ([]pci.Device, error) { return nil, model.ErrDisabled }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	chipset := d.Tab("Motherboard").Frame("Chipset")
	for _, label := range chipset.Labels {
		if label.Value.State != model.StateUnavailable {
			t.Errorf("%s = %+v", label.Name, label.Value)
		}
	}
}

func TestMotherboardFailureMarksManufacturer(t *testing.T) {
	c := testMotherboard(nil, errors.New("no dmi"))

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err == nil {
		t.Fatal("expected an error")
	}
	label := d.Tab("Motherboard").Frame("Motherboard").Labels[0]
	if label.Value.State != model.StateUnknown {
		t.Errorf("state = %v, want unknown", label.Value.State)
	}
}

func TestMotherboardEFIKey(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{
			Subject: "SMT PK",
			Issuer:  "SMT PK",
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.Text != "SMT PK (subject) / SMT PK (issuer)" {
		t.Errorf("EFI PK = %q", value.Text)
	}
	if value.State != model.StateKnown {
		t.Errorf("state = %v", value.State)
	}
}

func TestMotherboardEFIKeyOnlyOneHalf(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{
			Subject: "SMT PK",
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.Text != "SMT PK (subject) /  (issuer)" {
		t.Errorf("EFI PK = %q", value.Text)
	}
}

func TestMotherboardEFIKeyAbsent(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.Text != "" {
		t.Errorf("text = %q, want empty", value.Text)
	}
	if value.State != model.StateUnknown || value.Detail == "" {
		t.Errorf("EFI PK = %+v", value)
	}
}

func TestMotherboardEFIKeyToolUnavailable(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{}, efi.ErrToolUnavailable
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.State != model.StateUnavailable {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "efi-readvar is not installed" {
		t.Errorf("detail = %q", value.Detail)
	}
}

func TestMotherboardEFIKeyUnsupported(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{}, efi.ErrUnsupported
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.State != model.StateUnavailable {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "no user-mode access to EFI variables" {
		t.Errorf("detail = %q", value.Detail)
	}
}

func TestMotherboardEFIKeyReadFailure(t *testing.T) {
	c := testMotherboard(fixtureTable(t), nil)
	c.EFIKey = func(context.Context) (efi.Key, error) {
		return efi.Key{}, errors.New("exit status 1")
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(*d.Tab("Motherboard").Frame("BIOS"))["EFI PK"]
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
	if value.Detail != "exit status 1" {
		t.Errorf("detail = %q", value.Detail)
	}
}
