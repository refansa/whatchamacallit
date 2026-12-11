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
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

type monitorRecorder struct {
	output []byte
	calls  []string
}

func (r *monitorRecorder) run(_ context.Context, name string, _ ...string) ([]byte, error) {
	r.calls = append(r.calls, name)
	if r.output == nil {
		return nil, errors.New("not installed")
	}
	return r.output, nil
}

func TestMonitorAMDGPU(t *testing.T) {
	device := t.TempDir()
	hwmon := filepath.Join(device, hwmonDir, "hwmon0")
	writeFixture(t, filepath.Join(hwmon, gpuTemperatureFile), "42000\n")
	writeFixture(t, filepath.Join(hwmon, gpuCoreVoltageFile), "840\n")
	writeFixture(t, filepath.Join(hwmon, gpuPowerInputFile), "120000000\n")
	writeFixture(t, filepath.Join(hwmon, gpuCoreClockFile), "2100000000\n")
	writeFixture(t, filepath.Join(hwmon, gpuMemoryClockFile), "7000000000\n")
	writeFixture(t, filepath.Join(device, gpuBusyFile), "37\n")
	writeFixture(t, filepath.Join(device, gpuResourceFile), "0x00000000c0000000 0x00000000cfffffff 0x0000000000040200\n")

	adapters := []Adapter{
		{
			DriverKind: KindAMDGPU,
			Paths: AdapterPaths{
				Device: device,
				Hwmon:  hwmon,
				DRM:    "/sys/class/drm/card0",
			},
			VRAM: Memory{
				TotalBytes: 8 * 1024 * 1024 * 1024,
			},
		},
	}
	Monitorer{}.Read(adapters)
	telemetry := adapters[0].Telemetry
	if telemetry.Temperature.Value != 42 || !telemetry.Temperature.Known {
		t.Errorf("temperature = %+v", telemetry.Temperature)
	}
	if telemetry.Usage.Value != 37 || !telemetry.Usage.Known {
		t.Errorf("usage = %+v", telemetry.Usage)
	}
	if telemetry.CoreVoltage.Value != 0.84 || !telemetry.CoreVoltage.Known {
		t.Errorf("voltage = %+v", telemetry.CoreVoltage)
	}
	if telemetry.Power.Value != 120 || !telemetry.Power.Known {
		t.Errorf("power = %+v", telemetry.Power)
	}
	if telemetry.CoreClock.Value != 2100 || !telemetry.CoreClock.Known {
		t.Errorf("core clock = %+v", telemetry.CoreClock)
	}
	if telemetry.MemoryClock.Value != 7000 || !telemetry.MemoryClock.Known {
		t.Errorf("memory clock = %+v", telemetry.MemoryClock)
	}
	if !adapters[0].BAR.Known || adapters[0].BAR.Enabled {
		t.Errorf("bar = %+v", adapters[0].BAR)
	}
}

func TestMonitorAMDGPUPowerAverageFallback(t *testing.T) {
	device := t.TempDir()
	hwmon := filepath.Join(device, hwmonDir, "hwmon0")
	writeFixture(t, filepath.Join(hwmon, gpuPowerAverageFile), "90000000\n")
	adapters := []Adapter{
		{
			DriverKind: KindAMDGPU,
			Paths: AdapterPaths{
				Device: device,
				Hwmon:  hwmon,
			},
		},
	}
	Monitorer{}.Read(adapters)
	if adapters[0].Telemetry.Power.Value != 90 || !adapters[0].Telemetry.Power.Known {
		t.Errorf("power = %+v", adapters[0].Telemetry.Power)
	}
}

func TestMonitorPartialData(t *testing.T) {
	device := t.TempDir()
	hwmon := filepath.Join(device, hwmonDir, "hwmon0")
	writeFixture(t, filepath.Join(hwmon, gpuTemperatureFile), "50000\n")
	adapters := []Adapter{
		{
			DriverKind: KindAMDGPU,
			Paths: AdapterPaths{
				Device: device,
				Hwmon:  hwmon,
			},
		},
	}
	Monitorer{}.Read(adapters)
	telemetry := adapters[0].Telemetry
	if !telemetry.Temperature.Known || telemetry.Temperature.Value != 50 {
		t.Errorf("temperature = %+v", telemetry.Temperature)
	}
	if telemetry.Usage.Known || telemetry.CoreVoltage.Known || telemetry.Power.Known || telemetry.CoreClock.Known || telemetry.MemoryClock.Known {
		t.Errorf("telemetry = %+v", telemetry)
	}
	if adapters[0].BAR.Known {
		t.Errorf("bar = %+v", adapters[0].BAR)
	}
}

func TestMonitorResizableBar(t *testing.T) {
	tests := []struct {
		name    string
		content string
		enabled bool
	}{
		{
			name:    "bar covers vram",
			content: "0x0000000100000000 0x00000002ffffffff 0x0000000000040200\n",
			enabled: true,
		},
		{
			name:    "bar smaller than vram",
			content: "0x00000000c0000000 0x00000000cfffffff 0x0000000000040200\n",
			enabled: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := t.TempDir()
			writeFixture(t, filepath.Join(device, gpuResourceFile), test.content)
			adapters := []Adapter{
				{
					Paths: AdapterPaths{
						Device: device,
					},
					VRAM: Memory{
						TotalBytes: 8 * 1024 * 1024 * 1024,
					},
				},
			}
			Monitorer{}.Read(adapters)
			if !adapters[0].BAR.Known {
				t.Fatalf("bar = %+v", adapters[0].BAR)
			}
			if adapters[0].BAR.Enabled != test.enabled {
				t.Errorf("bar = %+v", adapters[0].BAR)
			}
		})
	}
}

func TestReadBarSize(t *testing.T) {
	device := t.TempDir()
	writeFixture(t, filepath.Join(device, gpuResourceFile), "0x0000000000000000 0x0000000000000000 0x0000000000000000\n0x0000000000001000 0x0000000000001fff 0x0000000000040200\n")
	size, ok := readBarSize(device)
	if !ok || size != 4096 {
		t.Errorf("size = %d/%v", size, ok)
	}
	if size, ok := readBarSize(t.TempDir()); ok || size != 0 {
		t.Errorf("missing = %d/%v", size, ok)
	}
}

func TestMonitorNvidia(t *testing.T) {
	recorder := &monitorRecorder{
		output: []byte("54, 23, 35.42, 1920, 7000, 00000000:01:00.0\n60, 40, 200.00, 2100, 7000, 00000000:02:00.0\n"),
	}
	adapters := []Adapter{
		{
			DriverKind: KindNvidia,
			BusID:      "0000:01:00.0",
		},
		{
			DriverKind: KindNvidia,
			BusID:      "0000:02:00.0",
		},
	}
	Monitorer{Run: recorder.run}.Read(adapters)
	if len(recorder.calls) != 1 {
		t.Errorf("calls = %v", recorder.calls)
	}
	first := adapters[0].Telemetry
	if first.Temperature.Value != 54 || first.Usage.Value != 23 || first.Power.Value != 35.42 {
		t.Errorf("first = %+v", first)
	}
	if first.CoreClock.Value != 1920 || first.MemoryClock.Value != 7000 {
		t.Errorf("first clocks = %+v", first)
	}
	second := adapters[1].Telemetry
	if second.Temperature.Value != 60 || second.CoreClock.Value != 2100 {
		t.Errorf("second = %+v", second)
	}
}

func TestMonitorNvidiaUnavailableValues(t *testing.T) {
	recorder := &monitorRecorder{
		output: []byte("[N/A], [N/A], [N/A], [N/A], [N/A], 00000000:01:00.0\n"),
	}
	adapters := []Adapter{
		{
			DriverKind: KindNvidia,
			BusID:      "0000:01:00.0",
		},
	}
	Monitorer{Run: recorder.run}.Read(adapters)
	telemetry := adapters[0].Telemetry
	if telemetry.Temperature.Known || telemetry.Usage.Known || telemetry.Power.Known || telemetry.CoreClock.Known || telemetry.MemoryClock.Known {
		t.Errorf("telemetry = %+v", telemetry)
	}
}

func TestMonitorNvidiaZeroClocks(t *testing.T) {
	recorder := &monitorRecorder{
		output: []byte("54, 23, 35.42, 0, 0, 00000000:01:00.0\n"),
	}
	adapters := []Adapter{
		{
			DriverKind: KindNvidia,
			BusID:      "0000:01:00.0",
		},
	}
	Monitorer{Run: recorder.run}.Read(adapters)
	if adapters[0].Telemetry.CoreClock.Known || adapters[0].Telemetry.MemoryClock.Known {
		t.Errorf("clocks = %+v", adapters[0].Telemetry)
	}
}

func TestMonitorRadeon(t *testing.T) {
	device := t.TempDir()
	hwmon := filepath.Join(device, hwmonDir, "hwmon0")
	writeFixture(t, filepath.Join(hwmon, gpuTemperatureFile), "45000\n")
	debug := t.TempDir()
	writeFixture(t, filepath.Join(debug, "0", radeonPMInfoFile), "uvd    vclk: 0 dclk: 0\npower level 0    sclk: 50000 mclk: 150000 vddc: 950 vddci: 0\n")
	adapters := []Adapter{
		{
			DriverKind: KindRadeon,
			Paths: AdapterPaths{
				Device: device,
				Hwmon:  hwmon,
				DRM:    "/sys/class/drm/card0",
			},
		},
	}
	Monitorer{DebugRoot: debug}.Read(adapters)
	telemetry := adapters[0].Telemetry
	if telemetry.Temperature.Value != 45 || !telemetry.Temperature.Known {
		t.Errorf("temperature = %+v", telemetry.Temperature)
	}
	if telemetry.CoreVoltage.Value != 0.95 || !telemetry.CoreVoltage.Known {
		t.Errorf("voltage = %+v", telemetry.CoreVoltage)
	}
	if telemetry.CoreClock.Value != 500 || !telemetry.CoreClock.Known {
		t.Errorf("core clock = %+v", telemetry.CoreClock)
	}
	if telemetry.MemoryClock.Value != 1500 || !telemetry.MemoryClock.Known {
		t.Errorf("memory clock = %+v", telemetry.MemoryClock)
	}
}

func TestMonitorNouveau(t *testing.T) {
	device := t.TempDir()
	hwmon := filepath.Join(device, hwmonDir, "hwmon0")
	writeFixture(t, filepath.Join(hwmon, gpuTemperatureFile), "40000\n")
	debug := t.TempDir()
	writeFixture(t, filepath.Join(debug, "1", nouveauPStateFile), "00: core 300 MHz memory 405 MHz\n* 03: core 405 MHz memory 810 MHz\n")
	adapters := []Adapter{
		{
			DriverKind: KindNouveau,
			Paths: AdapterPaths{
				Device: device,
				Hwmon:  hwmon,
				DRM:    "/sys/class/drm/card1",
			},
		},
	}
	Monitorer{DebugRoot: debug}.Read(adapters)
	telemetry := adapters[0].Telemetry
	if telemetry.Temperature.Value != 40 || !telemetry.Temperature.Known {
		t.Errorf("temperature = %+v", telemetry.Temperature)
	}
	if telemetry.CoreClock.Value != 405 || telemetry.MemoryClock.Value != 810 {
		t.Errorf("clocks = %+v", telemetry)
	}
}

func TestMonitorI915(t *testing.T) {
	drm := t.TempDir()
	writeFixture(t, filepath.Join(drm, gpuIntelClockFile), "300\n")
	adapters := []Adapter{
		{
			DriverKind: KindI915,
			Paths: AdapterPaths{
				DRM: drm,
			},
		},
	}
	Monitorer{}.Read(adapters)
	if adapters[0].Telemetry.CoreClock.Value != 300 || !adapters[0].Telemetry.CoreClock.Known {
		t.Errorf("core clock = %+v", adapters[0].Telemetry.CoreClock)
	}
	if adapters[0].Telemetry.MemoryClock.Known {
		t.Errorf("memory clock = %+v", adapters[0].Telemetry.MemoryClock)
	}
}

func TestMonitorI915ZeroClock(t *testing.T) {
	drm := t.TempDir()
	writeFixture(t, filepath.Join(drm, gpuIntelClockFile), "0\n")
	adapters := []Adapter{
		{
			DriverKind: KindI915,
			Paths: AdapterPaths{
				DRM: drm,
			},
		},
	}
	Monitorer{}.Read(adapters)
	if adapters[0].Telemetry.CoreClock.Known {
		t.Errorf("core clock = %+v", adapters[0].Telemetry.CoreClock)
	}
}
