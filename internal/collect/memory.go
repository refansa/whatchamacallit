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

// Reference documentation:
// https://www.dmtf.org/sites/default/files/standards/documents/DSP0134_3.8.0.pdf

package collect

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/dmi"
)

type Memory struct {
	Table    func() (*dmi.Table, error)
	Fallback func() ([]dmi.MemoryDevice, bool)
}

func NewMemory() Memory {
	return Memory{
		Table:    dmi.Read,
		Fallback: dmi.FallbackMemory,
	}
}

func NewMemoryWithConfig(cfg *config.Config) Memory {
	c := NewMemory()
	if cfg.DisabledSubsystem("dmi") {
		c.Table = disabledDMI
		c.Fallback = func() ([]dmi.MemoryDevice, bool) {
			return nil, false
		}
	}
	return c
}

func (c Memory) Name() string {
	return "memory"
}

func (c Memory) Fill(ctx context.Context, d *model.Data) error {
	table, err := c.Table()
	if errors.Is(err, model.ErrDisabled) || dmiUnavailable(err) {
		fillUnavailableMemory(d, err)
		return nil
	}
	if err == nil {
		devices := table.MemoryDevices()
		if len(devices) == 0 {
			devices = c.fallbackDevices()
		}
		return fillMemoryDevices(d, devices)
	}
	if devices := c.fallbackDevices(); devices != nil {
		return fillMemoryDevices(d, devices)
	}
	fillUnavailableMemory(d, err)
	return err
}

func (c Memory) fallbackDevices() []dmi.MemoryDevice {
	if c.Fallback == nil {
		return nil
	}
	devices, ok := c.Fallback()
	if !ok {
		return nil
	}
	return devices
}

func fillMemoryDevices(d *model.Data, devices []dmi.MemoryDevice) error {
	tab := d.Tab("Memory")
	frames := make([]model.Frame, 0, 2)
	index := 0
	unknownSlots := make([]string, 0, 2)
	for _, device := range devices {
		if !device.Occupied() {
			continue
		}
		if !device.SizeKnown {
			unknownSlots = append(unknownSlots, device.Locator)
			continue
		}
		labels := make([]model.Label, 0, len(dimmLabels))
		labels = appendText(labels, "Manufacturer", device.Manufacturer)
		labels = appendText(labels, "Part Number", device.PartNumber)
		labels = append(labels,
			model.Label{
				Name:  "Type",
				Value: model.Known(dmi.MemoryTypeName(device.Type)),
			},
			model.Label{
				Name:  "Type Detail",
				Value: model.Known(dmi.MemoryTypeDetail(device.TypeDetail)),
			},
		)
		labels = appendText(labels, "Device Locator", device.Locator)
		labels = appendText(labels, "Bank Locator", device.BankLocator)
		labels = append(labels,
			model.Label{
				Name:  "Size",
				Value: model.Known(strconv.FormatUint(device.SizeMB, 10) + " MBytes"),
			},
			model.Label{
				Name:  "Rank",
				Value: rankValue(&device),
			},
			model.Label{
				Name:  "Speed",
				Value: model.Known(speedValue(&device)),
			},
			model.Label{
				Name:  "Voltage",
				Value: model.Known(voltageValue(&device)),
			},
		)
		frames = append(frames, model.DIMMFrame(index, labels))
		index++
	}
	tab.Frames = frames
	if len(unknownSlots) > 0 {
		return fmt.Errorf("memory slots with unknown size: %s", strings.Join(unknownSlots, ", "))
	}
	return nil
}

func appendText(labels []model.Label, name, value string) []model.Label {
	if value == "" {
		return labels
	}
	return append(labels, model.Label{
		Name:  name,
		Value: model.Known(value),
	})
}

func fillUnavailableMemory(d *model.Data, err error) {
	tab := d.Tab("Memory")
	tab.Frames = nil
	frame := tab.Frame("Memory")
	for _, name := range dimmLabels {
		frame.Set(name, model.Unavailable(err.Error()))
	}
}

var dimmLabels = []string{
	"Manufacturer",
	"Part Number",
	"Type",
	"Type Detail",
	"Device Locator",
	"Bank Locator",
	"Size",
	"Rank",
	"Speed",
	"Voltage",
}

func rankValue(device *dmi.MemoryDevice) model.Value {
	if !device.RankKnown {
		return model.Known("")
	}
	return model.Known(strconv.FormatUint(uint64(device.Rank), 10))
}

const millivoltsPerVolt = 1000

func voltageValue(device *dmi.MemoryDevice) string {
	minimum, configured, maximum := "", "", ""
	if device.MinimumVoltage > 0 {
		minimum = formatVoltage(device.MinimumVoltage)
	}
	if device.ConfiguredVoltage > 0 {
		configured = formatVoltage(device.ConfiguredVoltage)
	}
	if device.MaximumVoltage > 0 {
		maximum = formatVoltage(device.MaximumVoltage)
	}
	return format.VoltageComposite(minimum, configured, maximum)
}

func formatVoltage(millivolts uint16) string {
	return fmt.Sprintf("%.3f V", float64(millivolts)/millivoltsPerVolt)
}

func speedValue(device *dmi.MemoryDevice) string {
	configured := ""
	if device.ConfiguredSpeed > 0 {
		configured = strconv.FormatUint(uint64(device.ConfiguredSpeed), 10) + " MT/s"
	}
	maximum := ""
	if device.MaximumSpeed > 0 {
		maximum = strconv.FormatUint(uint64(device.MaximumSpeed), 10) + " MT/s"
	}
	return format.SpeedComposite(configured, maximum)
}
