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

package pci

// Reference documentation:
// https://docs.kernel.org/PCI/sysfs-pci.html

import (
	"os"
	"strings"
)

const (
	sysfsDeviceRoot = "/sys/bus/pci/devices"
	vendorFile      = "/vendor"
	deviceFile      = "/device"
	classFile       = "/class"
)

func Read() ([]Device, error) {
	entries, err := os.ReadDir(sysfsDeviceRoot)
	if err != nil {
		return nil, err
	}
	devices := make([]Device, 0, len(entries))
	for _, entry := range entries {
		device, err := readSysfsDevice(sysfsDeviceRoot, entry.Name())
		if err != nil {
			continue
		}
		devices = append(devices, device)
	}
	return devices, nil
}

func readSysfsDevice(root, address string) (Device, error) {
	path := root + "/" + address
	vendor, err := readSysfsValue(path + vendorFile)
	if err != nil {
		return Device{}, err
	}
	device, err := readSysfsValue(path + deviceFile)
	if err != nil {
		return Device{}, err
	}
	class, err := readSysfsValue(path + classFile)
	if err != nil {
		return Device{}, err
	}
	return parseSysfsDevice(address, vendor, device, class)
}

func readSysfsValue(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func parseSysfsDevice(address, vendor, device, class string) (Device, error) {
	vendorID, err := parseHex16(vendor)
	if err != nil {
		return Device{}, err
	}
	deviceID, err := parseHex16(device)
	if err != nil {
		return Device{}, err
	}
	classCode, err := parseHex32(class)
	if err != nil {
		return Device{}, err
	}
	return Device{
		Address:    address,
		BusAddress: address,
		VendorID:   vendorID,
		DeviceID:   deviceID,
		Class:      classCode,
	}, nil
}
