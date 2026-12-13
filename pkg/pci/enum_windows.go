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

//go:build windows

package pci

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry
// https://learn.microsoft.com/en-us/windows-hardware/drivers/install/device-identification-strings
// https://learn.microsoft.com/en-us/windows/win32/api/setupapi/nf-setupapi-setupdigetclassdevsw

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	enumPCIRoot             = `SYSTEM\CurrentControlSet\Enum\PCI`
	hardwareIDName          = "HardwareID"
	compatIDName            = "CompatibleIDs"
	locationInformationName = "LocationInformation"
	friendlyNameValue       = "FriendlyName"
	deviceDescValue         = "DeviceDesc"
	locationFormat          = "PCI bus %d, device %d, function %d"
	pciDomain               = 0
	pciEnumerator           = "PCI"
)

func Read() ([]Device, error) {
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, enumPCIRoot, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	vendors, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}
	present := presentInstances()
	devices := make([]Device, 0, len(vendors))
	for _, vendor := range vendors {
		devices = append(devices, readVendor(root, vendor, present)...)
	}
	return devices, nil
}

func presentInstances() map[string]struct{} {
	set, err := windows.SetupDiGetClassDevsEx(nil, pciEnumerator, 0, windows.DIGCF_PRESENT|windows.DIGCF_ALLCLASSES, 0, "")
	if err != nil {
		return nil
	}
	defer func() { _ = windows.SetupDiDestroyDeviceInfoList(set) }()

	present := make(map[string]struct{})
	for index := 0; ; index++ {
		info, err := windows.SetupDiEnumDeviceInfo(set, index)
		if err != nil {
			break
		}
		id, err := windows.SetupDiGetDeviceInstanceId(set, info)
		if err != nil {
			continue
		}
		present[strings.ToUpper(id)] = struct{}{}
	}
	if len(present) == 0 {
		return nil
	}
	return present
}

func readVendor(root registry.Key, vendor string, present map[string]struct{}) []Device {
	key, err := registry.OpenKey(root, vendor, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer func() { _ = key.Close() }()

	instances, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	devices := make([]Device, 0, len(instances))
	for _, instance := range instances {
		if present != nil {
			full := pciEnumerator + `\` + vendor + `\` + instance
			if _, ok := present[strings.ToUpper(full)]; !ok {
				continue
			}
		}
		if device, ok := readInstance(key, instance); ok {
			devices = append(devices, device)
		}
	}
	return devices
}

func readInstance(parent registry.Key, instance string) (Device, bool) {
	key, err := registry.OpenKey(parent, instance, registry.QUERY_VALUE)
	if err != nil {
		return Device{}, false
	}
	defer func() { _ = key.Close() }()

	hardware, _, err := key.GetStringsValue(hardwareIDName)
	if err != nil {
		return Device{}, false
	}
	vendorID, deviceID, ok := instanceID(hardware)
	if !ok {
		return Device{}, false
	}
	compatible, _, _ := key.GetStringsValue(compatIDName)
	location, _, _ := key.GetStringValue(locationInformationName)
	busAddress, _ := parseLocation(location)
	return Device{
		Address:    instance,
		BusAddress: busAddress,
		Name:       deviceName(key),
		VendorID:   vendorID,
		DeviceID:   deviceID,
		Class:      classCode(compatible),
	}, true
}

func deviceName(key registry.Key) string {
	if name, _, err := key.GetStringValue(friendlyNameValue); err == nil && name != "" {
		return name
	}
	description, _, err := key.GetStringValue(deviceDescValue)
	if err != nil {
		return ""
	}
	if strings.HasPrefix(description, "@") {
		if index := strings.LastIndex(description, ";"); index >= 0 {
			return strings.TrimSpace(description[index+1:])
		}
	}
	return strings.TrimSpace(description)
}

func parseLocation(text string) (string, bool) {
	if open := strings.LastIndex(text, "("); open >= 0 {
		if close := strings.LastIndex(text, ")"); close > open {
			fields := strings.Split(text[open+1:close], ",")
			if len(fields) == 3 {
				bus, busErr := strconv.Atoi(strings.TrimSpace(fields[0]))
				device, deviceErr := strconv.Atoi(strings.TrimSpace(fields[1]))
				function, functionErr := strconv.Atoi(strings.TrimSpace(fields[2]))
				if busErr == nil && deviceErr == nil && functionErr == nil {
					return formatLocation(bus, device, function), true
				}
			}
		}
	}
	var bus, device, function int
	if _, err := fmt.Sscanf(text, locationFormat, &bus, &device, &function); err != nil {
		return "", false
	}
	return formatLocation(bus, device, function), true
}

func formatLocation(bus, device, function int) string {
	return fmt.Sprintf("%04x:%02x:%02x.%x", pciDomain, bus, device, function)
}
