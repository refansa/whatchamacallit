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

// Reference documentation:
// https://docs.kernel.org/hwmon/sysfs-interface.html
// https://docs.kernel.org/gpu/amdgpu/thermal.html
// https://docs.kernel.org/gpu/amdgpu/driver-misc.html
// https://www.kernel.org/doc/html/latest/PCI/sysfs-pci.html
// https://docs.nvidia.com/deploy/nvidia-smi/index.html

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	gpuBusyFile          = "gpu_busy_percent"
	gpuTemperatureFile   = "temp1_input"
	gpuCoreVoltageFile   = "in0_input"
	gpuPowerInputFile    = "power1_input"
	gpuPowerAverageFile  = "power1_average"
	gpuCoreClockFile     = "freq1_input"
	gpuMemoryClockFile   = "freq2_input"
	gpuIntelClockFile    = "gt_cur_freq_mhz"
	gpuResourceFile      = "resource"
	radeonPMInfoFile     = "radeon_pm_info"
	nouveauPStateFile    = "pstate"
	milliScale           = 1000.0
	microScale           = 1e6
	radeonClockScale     = 100.0
	radeonActiveLine     = 2
	resourceFields       = 3
	barVRAMScale         = 9
	barTotalScale        = 10
	barSizeIncrement     = 1
	nvidiaQueryFields    = "temperature.gpu,utilization.gpu,power.draw,clocks.gr,clocks.mem,pci.bus_id"
	nvidiaQueryFormat    = "--format=csv,noheader,nounits"
	nvidiaTemperatureIdx = 0
	nvidiaUsageIdx       = 1
	nvidiaPowerIdx       = 2
	nvidiaCoreClockIdx   = 3
	nvidiaMemoryClockIdx = 4
	nvidiaBusIDIdx       = 5
	nvidiaFieldCount     = 6
	pstateCoreField      = "core"
	pstateMemoryField    = "memory"
	radeonVoltageField   = "vddc:"
	radeonCoreField      = "sclk:"
	radeonMemoryField    = "mclk:"
)

func (m Monitorer) Read(adapters []Adapter) {
	nvidia := m.nvidiaReadings(adapters)
	for index := range adapters {
		adapter := &adapters[index]
		switch adapter.DriverKind {
		case KindUnknown, KindXe:
		case KindAMDGPU:
			readAMDGPU(adapter)
		case KindRadeon:
			m.readRadeon(adapter)
		case KindNouveau:
			m.readNouveau(adapter)
		case KindI915:
			readI915(adapter)
		case KindNvidia:
			if readings, ok := nvidia[normalizeBusID(adapter.BusID)]; ok {
				adapter.Telemetry = readings
			}
		}
		if bar, ok := readBarSize(adapter.Paths.Device); ok && adapter.VRAM.TotalBytes > 0 {
			adapter.BAR = ResizableBar{
				BarBytes:  bar,
				VRAMBytes: adapter.VRAM.TotalBytes,
				Enabled:   bar*barTotalScale >= adapter.VRAM.TotalBytes*barVRAMScale,
				Known:     true,
			}
		}
	}
}

func readAMDGPU(adapter *Adapter) {
	adapter.Telemetry.Temperature = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuTemperatureFile), milliScale)
	adapter.Telemetry.Usage = scaledFile(filepath.Join(adapter.Paths.Device, gpuBusyFile), 1)
	adapter.Telemetry.CoreVoltage = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuCoreVoltageFile), milliScale)
	adapter.Telemetry.Power = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuPowerInputFile), microScale)
	if !adapter.Telemetry.Power.Known {
		adapter.Telemetry.Power = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuPowerAverageFile), microScale)
	}
	adapter.Telemetry.CoreClock = clockFile(filepath.Join(adapter.Paths.Hwmon, gpuCoreClockFile), microScale)
	adapter.Telemetry.MemoryClock = clockFile(filepath.Join(adapter.Paths.Hwmon, gpuMemoryClockFile), microScale)
}

func readI915(adapter *Adapter) {
	adapter.Telemetry.CoreClock = clockFile(filepath.Join(adapter.Paths.DRM, gpuIntelClockFile), 1)
}

func (m Monitorer) readRadeon(adapter *Adapter) {
	adapter.Telemetry.Temperature = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuTemperatureFile), milliScale)
	number, ok := drmCardNumber(adapter.Paths.DRM)
	if !ok {
		return
	}
	data, err := os.ReadFile(filepath.Join(m.debugRoot(), strconv.Itoa(number), radeonPMInfoFile))
	if err != nil {
		return
	}
	readings := parseRadeonPMInfo(string(data))
	adapter.Telemetry.CoreVoltage = readings.CoreVoltage
	adapter.Telemetry.CoreClock = readings.CoreClock
	adapter.Telemetry.MemoryClock = readings.MemoryClock
}

func (m Monitorer) readNouveau(adapter *Adapter) {
	adapter.Telemetry.Temperature = scaledFile(filepath.Join(adapter.Paths.Hwmon, gpuTemperatureFile), milliScale)
	number, ok := drmCardNumber(adapter.Paths.DRM)
	if !ok {
		return
	}
	data, err := os.ReadFile(filepath.Join(m.debugRoot(), strconv.Itoa(number), nouveauPStateFile))
	if err != nil {
		return
	}
	readings := parseNouveauPState(string(data))
	adapter.Telemetry.CoreClock = readings.CoreClock
	adapter.Telemetry.MemoryClock = readings.MemoryClock
}

func (m Monitorer) nvidiaReadings(adapters []Adapter) map[string]Telemetry {
	readings := make(map[string]Telemetry)
	present := false
	for index := range adapters {
		if adapters[index].DriverKind == KindNvidia {
			present = true
			break
		}
	}
	if !present {
		return readings
	}
	output := m.query(context.Background(), nvidiaSMI, "--query-gpu="+nvidiaQueryFields, nvidiaQueryFormat)
	for _, line := range strings.Split(string(output), "\n") {
		telemetry, busID, ok := parseNvidiaLine(line)
		if !ok {
			continue
		}
		readings[normalizeBusID(busID)] = telemetry
	}
	return readings
}

func parseNvidiaLine(line string) (Telemetry, string, bool) {
	var telemetry Telemetry
	fields := strings.Split(line, ",")
	if len(fields) < nvidiaFieldCount {
		return telemetry, "", false
	}
	values := make([]string, nvidiaFieldCount)
	for index := range values {
		values[index] = strings.TrimSpace(fields[index])
	}
	telemetry.Temperature = parseNvidiaSample(values[nvidiaTemperatureIdx])
	telemetry.Usage = parseNvidiaSample(values[nvidiaUsageIdx])
	telemetry.Power = parseNvidiaSample(values[nvidiaPowerIdx])
	telemetry.CoreClock = guardClock(parseNvidiaSample(values[nvidiaCoreClockIdx]))
	telemetry.MemoryClock = guardClock(parseNvidiaSample(values[nvidiaMemoryClockIdx]))
	busID := values[nvidiaBusIDIdx]
	if normalizeBusID(busID) == "" {
		return telemetry, "", false
	}
	return telemetry, busID, true
}

func parseNvidiaSample(text string) Sample {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || strings.HasPrefix(trimmed, "[") {
		return Sample{}
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return Sample{}
	}
	return Sample{
		Value: value,
		Known: true,
	}
}

func parseRadeonPMInfo(text string) Telemetry {
	var telemetry Telemetry
	lines := nonEmptyLines(text)
	if len(lines) < radeonActiveLine {
		return telemetry
	}
	fields := strings.Fields(lines[radeonActiveLine-1])
	for index, field := range fields {
		if index+1 >= len(fields) {
			break
		}
		value, ok := parseLeadingNumber(fields[index+1])
		if !ok {
			continue
		}
		switch field {
		case radeonVoltageField:
			telemetry.CoreVoltage = Sample{
				Value: value / milliScale,
				Known: true,
			}
		case radeonCoreField:
			telemetry.CoreClock = guardClock(Sample{
				Value: value / radeonClockScale,
				Known: true,
			})
		case radeonMemoryField:
			telemetry.MemoryClock = guardClock(Sample{
				Value: value / radeonClockScale,
				Known: true,
			})
		}
	}
	return telemetry
}

func parseNouveauPState(text string) Telemetry {
	lines := nonEmptyLines(text)
	if len(lines) == 0 {
		return Telemetry{}
	}
	active := lines[0]
	for _, line := range lines {
		if strings.Contains(line, "*") {
			active = line
			break
		}
	}
	var telemetry Telemetry
	fields := strings.Fields(active)
	for index, field := range fields {
		if index+1 >= len(fields) {
			break
		}
		value, ok := parseLeadingNumber(fields[index+1])
		if !ok {
			continue
		}
		switch field {
		case pstateCoreField:
			telemetry.CoreClock = guardClock(Sample{
				Value: value,
				Known: true,
			})
		case pstateMemoryField:
			telemetry.MemoryClock = guardClock(Sample{
				Value: value,
				Known: true,
			})
		}
	}
	return telemetry
}

func nonEmptyLines(text string) []string {
	lines := make([]string, 0)
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func parseLeadingNumber(text string) (float64, bool) {
	number, _, _ := strings.Cut(text, "-")
	value, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func scaledFile(path string, scale float64) Sample {
	if path == "" {
		return Sample{}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Sample{}
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
	if err != nil {
		return Sample{}
	}
	return Sample{
		Value: value / scale,
		Known: true,
	}
}

func clockFile(path string, scale float64) Sample {
	return guardClock(scaledFile(path, scale))
}

func guardClock(sample Sample) Sample {
	if sample.Known && sample.Value == 0 {
		return Sample{}
	}
	return sample
}

func drmCardNumber(drm string) (int, bool) {
	if drm == "" {
		return 0, false
	}
	base := filepath.Base(drm)
	if !strings.HasPrefix(base, cardPrefix) {
		return 0, false
	}
	number, err := strconv.Atoi(strings.TrimPrefix(base, cardPrefix))
	if err != nil {
		return 0, false
	}
	return number, true
}

func readBarSize(device string) (uint64, bool) {
	if device == "" {
		return 0, false
	}
	data, err := os.ReadFile(filepath.Join(device, gpuResourceFile))
	if err != nil {
		return 0, false
	}
	var largest uint64
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < resourceFields {
			continue
		}
		start, startErr := parseResourceValue(fields[0])
		end, endErr := parseResourceValue(fields[1])
		if startErr != nil || endErr != nil || end < start || (start == 0 && end == 0) {
			continue
		}
		size := end - start + barSizeIncrement
		if size > largest {
			largest = size
		}
	}
	if largest == 0 {
		return 0, false
	}
	return largest, true
}

func parseResourceValue(text string) (uint64, error) {
	return strconv.ParseUint(strings.TrimPrefix(text, hexPrefix), hexBase, fileBits)
}

func (m Monitorer) query(parent context.Context, name string, args ...string) []byte {
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = probeTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	run := m.Run
	if run == nil {
		run = runProbe
	}
	output, err := run(ctx, name, args...)
	if err != nil {
		return nil
	}
	return output
}

func (m Monitorer) debugRoot() string {
	if m.DebugRoot == "" {
		return debugDRIRoot
	}
	return m.DebugRoot
}
