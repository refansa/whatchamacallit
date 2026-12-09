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
)

type Motherboard struct {
	Read          func() (*dmi.Table, error)
	FallbackBoard func() (dmi.Board, bool)
	FallbackBIOS  func() (dmi.BIOS, bool)
}

func NewMotherboard() Motherboard {
	return Motherboard{
		Read:          dmi.Read,
		FallbackBoard: dmi.FallbackBoard,
		FallbackBIOS:  dmi.FallbackBIOS,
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
		for _, name := range motherboardLabels {
			frame.Set(name, model.Unavailable(err.Error()))
		}
		biosFrame := d.Tab("Motherboard").Frame("BIOS")
		for _, name := range biosLabels {
			biosFrame.Set(name, model.Unavailable(err.Error()))
		}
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

	if board.Manufacturer == "" && err != nil {
		return err
	}
	return nil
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
