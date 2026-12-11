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

package gpu

// Reference documentation:
// https://vulkan.lunarg.com/doc/view/latest/linux/vulkaninfo.html
// https://registry.khronos.org/vulkan/specs/latest/man/html/VK_EXT_pci_bus_info.html
// https://registry.khronos.org/OpenCL/specs/3.0-unified/html/OpenCL_API.html
// https://manpages.debian.org/testing/clinfo/clinfo.1.en.html

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	computeUnitLabelCU  = "CU"
	computeUnitLabelWGP = "WGP"
	computeUnitLabelEU  = "EU"
	computeUnitLabelSM  = "SM"
	amdGFX10Major       = 10
	amdVendorIDValue    = 0x1002
	intelVendorIDValue  = 0x8086
	nvidiaVendorIDValue = 0x10de
	busIDBase           = 16
	vendorIDBits        = 16
	busIDParts          = 3
	vulkanGPUBlock      = "GPU"
	clinfoDeviceName    = "Device Name"
	clinfoVendorID      = "Device Vendor ID"
	clinfoDriverVersion = "Driver Version"
	clinfoComputeUnits  = "Max compute units"
	clinfoGFXMajor      = "Graphics IP MAJOR (AMD)"
	clinfoGFXHuman      = "Graphics IP (AMD)"
	clinfoPCIKHR        = "Device PCI bus info (KHR)"
	clinfoTopologyAMD   = "Device Topology (AMD)"
	clinfoTopologyNV    = "Device Topology (NV)"
	clinfoPCIBusNV      = "Device PCI bus (NV)"
	clinfoPCISlotNV     = "Device PCI slot (NV)"
	clinfoPCIDomainNV   = "Device PCI domain (NV)"
	vulkanDriverInfo    = "driverInfo"
	vulkanPCIDomain     = "pciDomain"
	vulkanPCIBus        = "pciBus"
	vulkanPCIDevice     = "pciDevice"
	vulkanPCIFunction   = "pciFunction"
	nvSlotDeviceShift   = 3
	nvSlotDeviceMask    = 0xff
	nvSlotFunctionMask  = 0x7
)

type Device struct {
	BusID         string
	DriverVersion string
	VersionSource VersionSource
	ComputeUnits  int
	ComputeUnit   string
}

func parseVulkanDevices(output []byte) []Device {
	devices := make([]Device, 0)
	var values map[string]string
	flush := func() {
		if values == nil {
			return
		}
		device := vulkanDevice(values)
		if device.BusID != "" || device.DriverVersion != "" {
			devices = append(devices, device)
		}
	}
	for _, line := range strings.Split(string(output), "\n") {
		trimmed := strings.TrimSpace(line)
		if isVulkanGPUHeader(trimmed) {
			flush()
			values = make(map[string]string)
			continue
		}
		if values == nil {
			continue
		}
		key, value, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	flush()
	sortDevices(devices)
	return devices
}

func isVulkanGPUHeader(line string) bool {
	if !strings.HasPrefix(line, vulkanGPUBlock) || !strings.HasSuffix(line, ":") {
		return false
	}
	number := strings.TrimSuffix(strings.TrimPrefix(line, vulkanGPUBlock), ":")
	_, err := strconv.Atoi(number)
	return err == nil
}

func vulkanDevice(values map[string]string) Device {
	device := Device{
		BusID:         vulkanBusID(values),
		DriverVersion: strings.TrimSpace(values[vulkanDriverInfo]),
	}
	if device.DriverVersion != "" {
		device.VersionSource = VersionVulkan
	}
	return device
}

func vulkanBusID(values map[string]string) string {
	domain, domainOK := vulkanInt(values, vulkanPCIDomain)
	bus, busOK := vulkanInt(values, vulkanPCIBus)
	device, deviceOK := vulkanInt(values, vulkanPCIDevice)
	function, functionOK := vulkanInt(values, vulkanPCIFunction)
	if !domainOK || !busOK || !deviceOK || !functionOK {
		return ""
	}
	return formatBusID(domain, bus, device, function)
}

func vulkanInt(values map[string]string, key string) (int, bool) {
	text, ok := values[key]
	if !ok {
		return 0, false
	}
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, false
	}
	return value, true
}

func parseOpenCLDevices(output []byte) []Device {
	devices := make([]Device, 0)
	var values map[string]string
	flush := func() {
		if values == nil {
			return
		}
		device := openCLDevice(values)
		if device.BusID != "" || device.DriverVersion != "" || device.ComputeUnits > 0 {
			devices = append(devices, device)
		}
	}
	for _, line := range strings.Split(string(output), "\n") {
		key, value, ok := clinfoLine(line)
		if !ok {
			continue
		}
		if key == clinfoDeviceName {
			flush()
			values = make(map[string]string)
		}
		if values == nil {
			continue
		}
		values[key] = value
	}
	flush()
	sortDevices(devices)
	return devices
}

func clinfoLine(line string) (string, string, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return "", "", false
	}
	if strings.HasPrefix(trimmed, "[") {
		end := strings.Index(trimmed, "]")
		if end < 0 {
			return "", "", false
		}
		trimmed = strings.TrimSpace(trimmed[end+1:])
	}
	index := strings.Index(trimmed, "  ")
	if index <= 0 {
		return "", "", false
	}
	return strings.TrimSpace(trimmed[:index]), strings.TrimSpace(trimmed[index:]), true
}

func openCLDevice(values map[string]string) Device {
	device := Device{
		BusID: openCLBusID(values),
	}
	if version := strings.TrimSpace(values[clinfoDriverVersion]); version != "" {
		device.DriverVersion = version
		device.VersionSource = VersionOpenCL
	}
	count, err := strconv.Atoi(strings.TrimSpace(values[clinfoComputeUnits]))
	if err != nil || count <= 0 {
		return device
	}
	label := computeUnitLabel(parseHexValue(values[clinfoVendorID]), gfxMajor(values))
	if label == "" {
		return device
	}
	device.ComputeUnits = count
	device.ComputeUnit = label
	return device
}

func gfxMajor(values map[string]string) int {
	if text, ok := values[clinfoGFXMajor]; ok {
		value, err := strconv.Atoi(strings.TrimSpace(text))
		if err == nil {
			return value
		}
	}
	if text, ok := values[clinfoGFXHuman]; ok {
		major, _, _ := strings.Cut(strings.TrimSpace(text), ".")
		value, err := strconv.Atoi(major)
		if err == nil {
			return value
		}
	}
	return 0
}

func computeUnitLabel(vendorID, major int) string {
	switch vendorID {
	case amdVendorIDValue:
		if major >= amdGFX10Major {
			return computeUnitLabelWGP
		}
		return computeUnitLabelCU
	case intelVendorIDValue:
		return computeUnitLabelEU
	case nvidiaVendorIDValue:
		return computeUnitLabelSM
	}
	return ""
}

func openCLBusID(values map[string]string) string {
	for _, key := range []string{
		clinfoPCIKHR,
		clinfoTopologyAMD,
		clinfoTopologyNV,
	} {
		if busID := normalizeBusID(values[key]); busID != "" {
			return busID
		}
	}
	bus, busOK := parseDecimal(values[clinfoPCIBusNV])
	slot, slotOK := parseDecimal(values[clinfoPCISlotNV])
	domain, _ := parseDecimal(values[clinfoPCIDomainNV])
	if !busOK || !slotOK {
		return ""
	}
	return formatBusID(domain, bus, (slot>>nvSlotDeviceShift)&nvSlotDeviceMask, slot&nvSlotFunctionMask)
}

func parseDecimal(text string) (int, bool) {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, false
	}
	return value, true
}

func parseHexValue(text string) int {
	trimmed := strings.TrimSpace(text)
	trimmed = strings.TrimPrefix(trimmed, "0x")
	trimmed = strings.TrimPrefix(trimmed, "0X")
	value, err := strconv.ParseUint(trimmed, busIDBase, vendorIDBits)
	if err != nil {
		return 0
	}
	return int(value)
}

func normalizeBusID(text string) string {
	text = strings.TrimSpace(text)
	if index := strings.LastIndex(text, ", "); index >= 0 {
		text = strings.TrimSpace(text[index+2:])
	}
	text = strings.ToLower(text)
	parts := strings.Split(text, ":")
	var domain, bus, remainder string
	switch len(parts) {
	case busIDParts:
		domain, bus, remainder = parts[0], parts[1], parts[2]
	case 2:
		domain, bus, remainder = "0", parts[0], parts[1]
	default:
		return ""
	}
	device, function, ok := strings.Cut(remainder, ".")
	if !ok {
		return ""
	}
	domainValue, domainErr := strconv.ParseUint(domain, busIDBase, vendorIDBits)
	busValue, busErr := strconv.ParseUint(bus, busIDBase, vendorIDBits)
	deviceValue, deviceErr := strconv.ParseUint(device, busIDBase, vendorIDBits)
	functionValue, functionErr := strconv.ParseUint(function, busIDBase, vendorIDBits)
	if domainErr != nil || busErr != nil || deviceErr != nil || functionErr != nil {
		return ""
	}
	return formatBusID(int(domainValue), int(busValue), int(deviceValue), int(functionValue))
}

func formatBusID(domain, bus, device, function int) string {
	return fmt.Sprintf("%04x:%02x:%02x.%x", domain, bus, device, function)
}

func mergeDevices(vulkan, opencl []Device) []Device {
	merged := make([]Device, 0, len(vulkan)+len(opencl))
	index := make(map[string]int, len(vulkan)+len(opencl))
	for _, devices := range [][]Device{
		vulkan,
		opencl,
	} {
		for _, device := range devices {
			if device.BusID == "" {
				merged = appendUnmatched(merged, device)
				continue
			}
			if position, ok := index[device.BusID]; ok {
				merged[position] = mergeDevice(merged[position], device)
				continue
			}
			index[device.BusID] = len(merged)
			merged = append(merged, device)
		}
	}
	sortDevices(merged)
	return merged
}

func appendUnmatched(devices []Device, device Device) []Device {
	for position := range devices {
		if devices[position].BusID == "" {
			devices[position] = mergeDevice(devices[position], device)
			return devices
		}
	}
	return append(devices, device)
}

func mergeDevice(base, extra Device) Device {
	if base.DriverVersion == "" && extra.DriverVersion != "" {
		base.DriverVersion = extra.DriverVersion
		base.VersionSource = extra.VersionSource
	}
	if base.ComputeUnits == 0 && extra.ComputeUnits > 0 {
		base.ComputeUnits = extra.ComputeUnits
		base.ComputeUnit = extra.ComputeUnit
	}
	if base.BusID == "" {
		base.BusID = extra.BusID
	}
	return base
}

func sortDevices(devices []Device) {
	sort.SliceStable(devices, func(left, right int) bool {
		return devices[left].BusID < devices[right].BusID
	})
}

func AttachProbes(adapters []Adapter, devices []Device, openGLDriver string) {
	for index := range adapters {
		adapter := &adapters[index]
		device, ok := selectDevice(adapter, len(adapters), devices)
		if !ok {
			continue
		}
		if adapter.UMD.Version == "" && device.DriverVersion != "" {
			adapter.UMD = DriverVersion{
				Version: device.DriverVersion,
				Source:  device.VersionSource,
			}
		}
		if adapter.ComputeUnits.Count == 0 && device.ComputeUnits > 0 && device.ComputeUnit != "" {
			adapter.ComputeUnits = ComputeUnit{
				Count: device.ComputeUnits,
				Label: device.ComputeUnit,
			}
		}
	}
	if len(adapters) == 1 && adapters[0].UMD.Version == "" && openGLDriver != "" {
		adapters[0].UMD = DriverVersion{
			Version: openGLDriver,
			Source:  VersionOpenGL,
		}
	}
}

func selectDevice(adapter *Adapter, adapterCount int, devices []Device) (Device, bool) {
	busID := normalizeBusID(adapter.BusID)
	if busID != "" {
		for _, device := range devices {
			if normalizeBusID(device.BusID) == busID {
				return device, true
			}
		}
	}
	if adapterCount == 1 && len(devices) == 1 {
		return devices[0], true
	}
	return Device{}, false
}
