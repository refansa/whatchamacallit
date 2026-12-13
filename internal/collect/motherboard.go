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

package collect

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/dmi"
	"github.com/refansa/whatchamacallit/pkg/efi"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

type Motherboard struct {
	Read          func() (*dmi.Table, error)
	FallbackBoard func() (dmi.Board, bool)
	FallbackBIOS  func() (dmi.BIOS, bool)
	Devices       func() ([]pci.Device, error)
	Names         func() (*pci.Names, error)
	EFIKey        func(ctx context.Context) (efi.Key, error)
}

func NewMotherboard() Motherboard {
	return Motherboard{
		Read:          dmi.Read,
		FallbackBoard: dmi.FallbackBoard,
		FallbackBIOS:  dmi.FallbackBIOS,
		Devices:       pci.Read,
		Names:         pci.SystemNames,
		EFIKey:        efi.Read,
	}
}

func NewMotherboardWithConfig(cfg *config.Config) Motherboard {
	c := NewMotherboard()
	if cfg.DisabledSubsystem("dmi") {
		c.Read = disabledDMI
		c.FallbackBoard = func() (dmi.Board, bool) {
			return dmi.Board{}, false
		}
		c.FallbackBIOS = func() (dmi.BIOS, bool) {
			return dmi.BIOS{}, false
		}
	}
	if cfg.DisabledSubsystem("pci") {
		c.Devices = disabledPCI
	}
	return c
}

func (c Motherboard) Name() string {
	return "motherboard"
}

func (c Motherboard) Fill(ctx context.Context, d *model.Data) error {
	frame := d.Tab("Motherboard").Frame("Motherboard")

	board := dmi.Board{}
	bios := dmi.BIOS{}
	table, err := c.Read()
	if errors.Is(err, model.ErrDisabled) {
		fillUnavailableMotherboard(d, err)
		fillEFIKey(ctx, d.Tab("Motherboard").Frame("BIOS"), c)
		return nil
	}
	if dmiUnavailable(err) {
		fillUnavailableMotherboard(d, err)
		fillEFIKey(ctx, d.Tab("Motherboard").Frame("BIOS"), c)
		fillChipset(d.Tab("Motherboard").Frame("Chipset"), c)
		return nil
	}
	if err == nil {
		if value, ok := table.Board(); ok {
			board = value
		}
		if value, ok := table.BIOS(); ok {
			bios = value
		}
	}
	if board.Manufacturer == "" || board.Model == "" || board.Revision == "" {
		if fallback, ok := c.FallbackBoard(); ok {
			if board.Manufacturer == "" {
				board.Manufacturer = fallback.Manufacturer
			}
			if board.Model == "" {
				board.Model = fallback.Model
			}
			if board.Revision == "" {
				board.Revision = fallback.Revision
			}
		}
	}
	if bios.Vendor == "" || bios.Version == "" || bios.Date == "" {
		if fallback, ok := c.FallbackBIOS(); ok {
			if bios.Vendor == "" {
				bios.Vendor = fallback.Vendor
			}
			if bios.Version == "" {
				bios.Version = fallback.Version
			}
			if bios.Date == "" {
				bios.Date = fallback.Date
			}
		}
	}

	frame.Set("Manufacturer", boardValue(board.Manufacturer, err))
	frame.Set("Model", model.Known(board.Model))
	frame.Set("Revision", model.Known(board.Revision))

	biosFrame := d.Tab("Motherboard").Frame("BIOS")
	biosFrame.Set("Brand", model.Known(bios.Vendor))
	biosFrame.Set("Version", model.Known(bios.Version))
	biosFrame.Set("Date", biosDate(bios.Date))
	if bios.ROMSizeKnown {
		if size, ok := romSize(tableVersion(table), bios.ROMSize); ok {
			biosFrame.Set("ROM Size", model.Known(size))
		} else {
			biosFrame.Set("ROM Size", model.Unknown("firmware reports no ROM size"))
		}
	} else {
		biosFrame.Set("ROM Size", model.Unknown("no SMBIOS table"))
	}

	fillEFIKey(ctx, biosFrame, c)

	fillChipset(d.Tab("Motherboard").Frame("Chipset"), c)

	if board.Manufacturer == "" && err != nil {
		return err
	}
	return nil
}

func fillUnavailableMotherboard(d *model.Data, err error) {
	detail := err.Error()
	board := d.Tab("Motherboard").Frame("Motherboard")
	for _, name := range motherboardLabels {
		board.Set(name, model.Unavailable(detail))
	}
	bios := d.Tab("Motherboard").Frame("BIOS")
	for _, name := range biosLabels {
		bios.Set(name, model.Unavailable(detail))
	}
}

func fillEFIKey(ctx context.Context, frame *model.Frame, c Motherboard) {
	key, err := c.EFIKey(ctx)
	switch {
	case errors.Is(err, efi.ErrToolUnavailable):
		frame.Set("EFI PK", model.Unavailable(err.Error()))
	case errors.Is(err, efi.ErrUnsupported):
		frame.Set("EFI PK", model.Unavailable(err.Error()))
	case err != nil:
		frame.Set("EFI PK", failed(err))
	case key.Empty():
		frame.Set("EFI PK", model.Unknown("no EFI Platform Key"))
	default:
		frame.Set("EFI PK", model.Known(fmt.Sprintf("%s (subject) / %s (issuer)", key.Subject, key.Issuer)))
	}
}

func fillChipset(frame *model.Frame, c Motherboard) {
	devices, err := c.Devices()
	if err != nil {
		frame.Set("Vendor", failed(err))
		frame.Set("Model", failed(err))
		return
	}
	device, ok := pci.FindChipset(devices)
	if !ok {
		frame.Set("Vendor", model.Unknown("no ISA bridge found"))
		frame.Set("Model", model.Unknown("no ISA bridge found"))
		return
	}
	names, _ := c.Names()
	vendor, chipset := chipsetValues(device, names)
	frame.Set("Vendor", vendor)
	frame.Set("Model", chipset)
}

func chipsetValues(device pci.Device, names *pci.Names) (model.Value, model.Value) {
	raw := fmt.Sprintf("%04x:%04x", device.VendorID, device.DeviceID)
	vendor := model.Known(raw)
	if name, ok := names.Vendor(device.VendorID); ok {
		vendor = model.Known(name)
	} else if name, ok := pci.VendorName(device.VendorID); ok {
		vendor = model.Known(name)
	}
	chipset := model.Known(raw)
	if name, ok := names.Device(device.VendorID, device.DeviceID); ok {
		chipset = model.Known(name)
	} else if device.Name != "" {
		chipset = model.Known(device.Name)
	}
	return vendor, chipset
}

var motherboardLabels = []string{
	"Manufacturer",
	"Model",
	"Revision",
}

var biosLabels = []string{
	"Brand",
	"Version",
	"Date",
	"ROM Size",
}

func biosDate(value string) model.Value {
	if value == "" {
		return model.Known("")
	}
	if _, err := time.Parse("01/02/2006", value); err != nil {
		result := model.Known(value)
		result.Detail = "unparseable firmware date"
		return result
	}
	return model.Known(value)
}

func tableVersion(table *dmi.Table) string {
	if table == nil {
		return ""
	}
	return table.Version
}

func romSize(version string, raw byte) (string, bool) {
	major, minor := smbiosVersion(version)
	if major > 3 || (major == 3 && minor >= 1) {
		if raw == 0 || raw == 0xFF {
			return "", false
		}
		return fmt.Sprintf("%d MB", raw), true
	}
	return fmt.Sprintf("%d KB", (int(raw)+1)*64), true
}

func smbiosVersion(version string) (int, int) {
	parts := strings.SplitN(version, ".", 2)
	if len(parts) == 0 {
		return 0, 0
	}
	major, _ := strconv.Atoi(parts[0])
	minor := 0
	if len(parts) == 2 {
		minor, _ = strconv.Atoi(parts[1])
	}
	return major, minor
}

func boardValue(value string, err error) model.Value {
	if value != "" {
		return model.Known(value)
	}
	if err != nil {
		return failed(err)
	}
	return model.Unknown("SMBIOS has no board manufacturer")
}
