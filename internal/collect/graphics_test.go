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
	"path/filepath"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/gpu"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

func fixtureNames(t *testing.T) *pci.Names {
	t.Helper()
	names, err := pci.LoadNames(filepath.Join("..", "..", "pkg", "pci", "testdata", "pci.ids"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func graphicsCollector(t *testing.T, adapters []gpu.Adapter, readErr error) collect.Graphics {
	t.Helper()
	names := fixtureNames(t)
	collector := collect.NewGraphics()
	collector.Read = func() ([]gpu.Adapter, error) {
		return adapters, readErr
	}
	collector.Names = func() (*pci.Names, error) {
		return names, nil
	}
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{
			OpenGL:     "4.6",
			Vulkan:     "1.3.275",
			OpenCL:     "3.0",
			RayTracing: true,
		}
	}
	return collector
}

func graphicsAdapters() []gpu.Adapter {
	return []gpu.Adapter{
		{
			Index:      0,
			VendorID:   0x8086,
			DeviceID:   0x5917,
			Driver:     "i915",
			DriverKind: gpu.KindI915,
			VBIOS:      "",
			Link: gpu.Link{
				CurrentGeneration: 3,
				CurrentWidth:      4,
				MaximumGeneration: 4,
				MaximumWidth:      16,
			},
			VRAM: gpu.Memory{
				TotalBytes: 8192 * 1024 * 1024,
			},
			BusID:   "0000:00:02.0",
			Primary: true,
			Paths: gpu.AdapterPaths{
				DRM:    "/sys/class/drm/card0",
				Device: "/sys/class/drm/card0/device",
			},
		},
		{
			Index:      1,
			VendorID:   0x10de,
			DeviceID:   0x2484,
			Driver:     "nvidia",
			DriverKind: gpu.KindNvidia,
			VBIOS:      "86.04.3B.40.4E",
			Link: gpu.Link{
				CurrentGeneration: 4,
				CurrentWidth:      16,
				MaximumGeneration: 4,
				MaximumWidth:      16,
			},
			VRAM: gpu.Memory{
				UsedBytes:  2 * 1024 * 1024 * 1024,
				TotalBytes: 8 * 1024 * 1024 * 1024,
				UsedKnown:  true,
			},
			BusID: "0000:01:00.0",
			Paths: gpu.AdapterPaths{
				DRM:    "/sys/class/drm/card1",
				Device: "/sys/class/drm/card1/device",
			},
		},
	}
}

func labelMap(frame model.Frame) map[string]model.Value {
	values := make(map[string]model.Value, len(frame.Labels))
	for _, label := range frame.Labels {
		values[label.Name] = label.Value
	}
	return values
}

func TestGraphicsFillsOneFramePerAdapter(t *testing.T) {
	collector := graphicsCollector(t, graphicsAdapters(), nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Graphics").Frames
	if len(frames) != 2 {
		t.Fatalf("frames = %d, want 2", len(frames))
	}
	if frames[0].Name != "Card 0 (primary)" || frames[1].Name != "Card 1" {
		t.Errorf("names = %q/%q", frames[0].Name, frames[1].Name)
	}
	first := labelMap(frames[0])
	if first["OpenGL"].Text != "4.6" || first["Vulkan"].Text != "1.3.275" || first["OpenCL"].Text != "3.0" {
		t.Errorf("apis = %q/%q/%q", first["OpenGL"].Text, first["Vulkan"].Text, first["OpenCL"].Text)
	}
	if !first["Vulkan Ray Tracing"].FlagOn() {
		t.Error("ray tracing flag not set")
	}
	if first["Vendor"].Text != "Intel Corporation" {
		t.Errorf("vendor = %q", first["Vendor"].Text)
	}
	if first["Model"].Text != "Kaby Lake-R GT2 [UHD Graphics 620]" {
		t.Errorf("model = %q", first["Model"].Text)
	}
	if first["Device ID"].Text != "0x8086:0x5917" {
		t.Errorf("device id = %q", first["Device ID"].Text)
	}
	if first["Vendor"].Detail != "0x8086:0x5917" {
		t.Errorf("detail = %q", first["Vendor"].Detail)
	}
	if first["Driver"].Text != "i915" {
		t.Errorf("driver = %q", first["Driver"].Text)
	}
	if first["Interface"].Text != "PCIe Gen3x4 (current) / Gen4x16 (max)" {
		t.Errorf("interface = %q", first["Interface"].Text)
	}
	if first["Memory"].Text != "??? / 8192 MiB" {
		t.Errorf("memory = %q", first["Memory"].Text)
	}
	second := labelMap(frames[1])
	if second["Model"].Text != "GA104 [GeForce RTX 3070]" {
		t.Errorf("model = %q", second["Model"].Text)
	}
	if second["VBIOS"].Text != "86.04.3B.40.4E" {
		t.Errorf("vbios = %q", second["VBIOS"].Text)
	}
	if second["Memory"].Text != "2048 MiB / 8192 MiB" {
		t.Errorf("memory = %q", second["Memory"].Text)
	}
	if second["Bus"].Text != "0000:01:00.0" {
		t.Errorf("bus = %q", second["Bus"].Text)
	}
}

func TestGraphicsUnknownDeviceUsesHex(t *testing.T) {
	adapter := gpu.Adapter{
		Index:    0,
		VendorID: 0x1234,
		DeviceID: 0x5678,
		BusID:    "0000:02:00.0",
	}
	collector := graphicsCollector(t, []gpu.Adapter{
		adapter,
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	values := labelMap(d.Tab("Graphics").Frames[0])
	if values["Vendor"].Text != "0x1234" {
		t.Errorf("vendor = %q", values["Vendor"].Text)
	}
	if values["Model"].Text != "0x1234:0x5678" {
		t.Errorf("model = %q", values["Model"].Text)
	}
}

func TestGraphicsUnboundDriverIsUnknown(t *testing.T) {
	collector := graphicsCollector(t, []gpu.Adapter{
		{
			Index:    0,
			VendorID: 0x8086,
			DeviceID: 0x5917,
			BusID:    "0000:00:02.0",
		},
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(d.Tab("Graphics").Frames[0])["Driver"]
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
}

func TestGraphicsNoAdapterRendersNoFrame(t *testing.T) {
	collector := graphicsCollector(t, nil, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if frames := d.Tab("Graphics").Frames; len(frames) != 0 {
		t.Errorf("frames = %d, want 0", len(frames))
	}
}

func TestGraphicsFailureRendersUnknown(t *testing.T) {
	collector := graphicsCollector(t, nil, errors.New("no drm"))

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	frames := d.Tab("Graphics").Frames
	if len(frames) != 1 {
		t.Fatalf("frames = %d, want 1", len(frames))
	}
	if frames[0].Labels[0].Value.State != model.StateUnknown {
		t.Errorf("state = %v", frames[0].Labels[0].Value.State)
	}
}

func TestGraphicsMissingBusIDIsUnknown(t *testing.T) {
	collector := graphicsCollector(t, []gpu.Adapter{
		{
			Index: 0,
		},
	}, nil)

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	value := labelMap(d.Tab("Graphics").Frames[0])["Bus"]
	if value.State != model.StateUnknown {
		t.Errorf("state = %v", value.State)
	}
}

func TestGraphicsHidesTheTabWhenEmpty(t *testing.T) {
	collector := graphicsCollector(t, nil, nil)
	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if !d.Tab("Graphics").Hidden {
		t.Error("empty Graphics tab should be hidden by default")
	}
}

func TestGraphicsKeepsTheTabWhenHidingIsOff(t *testing.T) {
	cfg := config.Default()
	cfg.HideEmptyGraphics = false
	collector := collect.NewGraphicsWithConfig(&cfg)
	collector.Read = func() ([]gpu.Adapter, error) {
		return nil, nil
	}
	collector.Names = func() (*pci.Names, error) {
		return nil, pci.ErrNamesUnavailable
	}
	collector.APIs = func() gpu.APIs {
		return gpu.APIs{}
	}

	d := &model.Data{}
	if err := collector.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if d.Tab("Graphics").Hidden {
		t.Error("Graphics tab should stay visible when the switch is off")
	}
}
