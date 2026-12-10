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

import (
	"golang.org/x/sys/windows/registry"
)

const (
	enumPCIRoot    = `SYSTEM\CurrentControlSet\Enum\PCI`
	hardwareIDName = "HardwareID"
	compatIDName   = "CompatibleIDs"
)

func Read() ([]Device, error) {
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, enumPCIRoot, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	vendors, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}
	devices := make([]Device, 0, len(vendors))
	for _, vendor := range vendors {
		devices = append(devices, readVendor(root, vendor)...)
	}
	return devices, nil
}

func readVendor(root registry.Key, vendor string) []Device {
	key, err := registry.OpenKey(root, vendor, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return nil
	}
	defer key.Close()

	instances, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	devices := make([]Device, 0, len(instances))
	for _, instance := range instances {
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
	defer key.Close()

	hardware, _, err := key.GetStringsValue(hardwareIDName)
	if err != nil {
		return Device{}, false
	}
	vendorID, deviceID, ok := instanceID(hardware)
	if !ok {
		return Device{}, false
	}
	compatible, _, _ := key.GetStringsValue(compatIDName)
	return Device{
		Address:  instance,
		VendorID: vendorID,
		DeviceID: deviceID,
		Class:    classCode(compatible),
	}, true
}
