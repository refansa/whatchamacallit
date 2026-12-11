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
// https://docs.kernel.org/gpu/amdgpu/thermal.html
// https://www.kernel.org/doc/html/latest/PCI/sysfs-pci.html
// https://docs.kernel.org/admin-guide/pm/cpufreq.html

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	pciDeviceRoot    = "/sys/bus/pci/devices"
	vendorFile       = "vendor"
	deviceFile       = "device"
	driverLink       = "driver"
	vbiosFile        = "vbios_version"
	currentSpeedFile = "current_link_speed"
	currentWidthFile = "current_link_width"
	maxSpeedFile     = "max_link_speed"
	maxWidthFile     = "max_link_width"
	ppDPMFile        = "pp_dpm_pcie"
	vramUsedFile     = "mem_info_vram_used"
	vramTotalFile    = "mem_info_vram_total"
	nvidiaSMI        = "nvidia-smi"
	hexPrefix        = "0x"
	hexBase          = 16
	decimalBase      = 10
	fileBits         = 64
)

func enrichFromPCI(adapter *Adapter) {
	sysfsEnrich(adapter, filepath.Join(pciDeviceRoot, adapter.BusID))
}

func sysfsEnrich(adapter *Adapter, device string) {
	adapter.Paths.Device = device
	adapter.Paths.Hwmon = firstHwmon(device)
	adapter.VendorID = fileHex16(filepath.Join(device, vendorFile))
	adapter.DeviceID = fileHex16(filepath.Join(device, deviceFile))
	adapter.Driver = driverName(device)
	adapter.DriverKind = ParseDriver(adapter.Driver)
	adapter.VBIOS = vbiosVersion(device, adapter)
	adapter.Link = readLink(device, adapter.DriverKind)
	adapter.VRAM = readMemory(device)
}

func fileHex16(path string) uint16 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	text := strings.TrimPrefix(strings.TrimSpace(string(data)), hexPrefix)
	value, err := strconv.ParseUint(text, hexBase, 16)
	if err != nil {
		return 0
	}
	return uint16(value)
}

func driverName(device string) string {
	resolved, err := filepath.EvalSymlinks(filepath.Join(device, driverLink))
	if err != nil {
		return ""
	}
	return filepath.Base(resolved)
}

func vbiosVersion(device string, adapter *Adapter) string {
	if data, err := os.ReadFile(filepath.Join(device, vbiosFile)); err == nil {
		return strings.TrimSpace(string(data))
	}
	if adapter.DriverKind != KindNvidia {
		return ""
	}
	return nvidiaVBIOS(adapter.BusID)
}

func nvidiaVBIOS(busID string) string {
	path, err := exec.LookPath(nvidiaSMI)
	if err != nil {
		return ""
	}
	output, err := exec.Command(path, "--query-gpu=vbios_version", "--format=csv,noheader", "--id="+busID).Output()
	if err != nil {
		return ""
	}
	return parseVBIOS(output)
}

func parseVBIOS(output []byte) string {
	line, _, _ := strings.Cut(string(output), "\n")
	return strings.TrimSpace(line)
}

func readLink(device string, kind Kind) Link {
	if kind == KindAMDGPU || kind == KindNouveau {
		if data, err := os.ReadFile(filepath.Join(device, ppDPMFile)); err == nil {
			speed, width, ok := activeProfile(strings.Split(string(data), "\n"))
			if ok {
				return Link{
					CurrentGeneration: generationForSpeed(speed),
					CurrentWidth:      width,
					MaximumGeneration: generationForSpeed(fileText(device, maxSpeedFile)),
					MaximumWidth:      fileInt(device, maxWidthFile),
				}
			}
		}
	}
	return Link{
		CurrentGeneration: generationForSpeed(fileText(device, currentSpeedFile)),
		CurrentWidth:      fileInt(device, currentWidthFile),
		MaximumGeneration: generationForSpeed(fileText(device, maxSpeedFile)),
		MaximumWidth:      fileInt(device, maxWidthFile),
	}
}

func readMemory(device string) Memory {
	total := fileUint(device, vramTotalFile)
	used := fileUint(device, vramUsedFile)
	return Memory{
		UsedBytes:  used,
		TotalBytes: total,
		UsedKnown:  used > 0,
	}
}

func fileText(device, name string) string {
	data, err := os.ReadFile(filepath.Join(device, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func fileInt(device, name string) int {
	value, err := strconv.Atoi(fileText(device, name))
	if err != nil {
		return 0
	}
	return value
}

func fileUint(device, name string) uint64 {
	value, err := strconv.ParseUint(fileText(device, name), decimalBase, fileBits)
	if err != nil {
		return 0
	}
	return value
}
