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

package pci

// Reference documentation:
// https://learn.microsoft.com/en-us/windows-hardware/drivers/install/device-identification-strings
// https://learn.microsoft.com/en-us/windows-hardware/drivers/install/specifying-hardware-ids-for-a-pci-device

import (
	"strconv"
	"strings"
)

const (
	vendorPrefix        = `PCI\VEN_`
	vendorSeparator     = "&DEV_"
	classPrefix         = "CC_"
	classCodeDigits     = 6
	classSubclassDigits = 4
	subclassShift       = 8
)

func parseInstanceID(id string) (uint16, uint16, bool) {
	if !strings.HasPrefix(id, vendorPrefix) {
		return 0, 0, false
	}
	rest := id[len(vendorPrefix):]
	vendorText, deviceText, found := strings.Cut(rest, vendorSeparator)
	if !found {
		return 0, 0, false
	}
	if end := strings.IndexByte(deviceText, '&'); end >= 0 {
		deviceText = deviceText[:end]
	}
	vendor, err := strconv.ParseUint(vendorText, 16, 16)
	if err != nil {
		return 0, 0, false
	}
	device, err := strconv.ParseUint(deviceText, 16, 16)
	if err != nil {
		return 0, 0, false
	}
	return uint16(vendor), uint16(device), true
}

func parseClassID(id string) (uint32, bool) {
	index := strings.Index(id, classPrefix)
	if index < 0 {
		return 0, false
	}
	text := id[index+len(classPrefix):]
	if end := strings.IndexByte(text, '&'); end >= 0 {
		text = text[:end]
	}
	value, err := strconv.ParseUint(text, 16, 32)
	if err != nil {
		return 0, false
	}
	switch len(text) {
	case classSubclassDigits:
		return uint32(value) << subclassShift, true
	case classCodeDigits:
		return uint32(value), true
	default:
		return 0, false
	}
}

func instanceID(ids []string) (uint16, uint16, bool) {
	for _, id := range ids {
		if vendor, device, ok := parseInstanceID(id); ok {
			return vendor, device, true
		}
	}
	return 0, 0, false
}

func classCode(ids []string) uint32 {
	for _, id := range ids {
		if class, ok := parseClassID(id); ok {
			return class
		}
	}
	return 0
}
