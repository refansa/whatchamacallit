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

package gpu

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry
// https://learn.microsoft.com/en-us/windows-hardware/drivers/install/device-identification-strings

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	enumPCIRoot       = `SYSTEM\CurrentControlSet\Enum\PCI`
	displayClassRoot  = `SYSTEM\CurrentControlSet\Control\Class`
	driverValueName   = "Driver"
	driverVersionName = "DriverVersion"
	instanceSeparator = `\`
	vendorIDFormat    = "VEN_%04X&DEV_%04X"
)

func enrichFromPCI(adapter *Adapter) {
	version, ok := windowsDriverVersion(adapter)
	if !ok {
		return
	}
	adapter.UMD = DriverVersion{
		Version: version,
		Source:  VersionRegistry,
	}
}

func windowsDriverVersion(adapter *Adapter) (string, bool) {
	instance, ok := windowsInstancePath(adapter)
	if !ok {
		return "", false
	}
	deviceKey, err := registry.OpenKey(registry.LOCAL_MACHINE, enumPCIRoot+instanceSeparator+instance, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = deviceKey.Close() }()
	driver, _, err := deviceKey.GetStringValue(driverValueName)
	if err != nil || driver == "" {
		return "", false
	}
	classKey, err := registry.OpenKey(registry.LOCAL_MACHINE, displayClassRoot+instanceSeparator+driver, registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = classKey.Close() }()
	version, _, err := classKey.GetStringValue(driverVersionName)
	if err != nil || version == "" {
		return "", false
	}
	return version, true
}

func windowsInstancePath(adapter *Adapter) (string, bool) {
	instance := adapter.Paths.InstanceID
	if instance == "" {
		return "", false
	}
	if strings.Contains(instance, instanceSeparator) {
		return instance, true
	}
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, enumPCIRoot, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return "", false
	}
	defer func() { _ = root.Close() }()
	vendors, err := root.ReadSubKeyNames(-1)
	if err != nil {
		return "", false
	}
	prefix := fmt.Sprintf(vendorIDFormat, adapter.VendorID, adapter.DeviceID)
	for _, vendor := range vendors {
		if !strings.HasPrefix(vendor, prefix) {
			continue
		}
		key, err := registry.OpenKey(root, vendor, registry.ENUMERATE_SUB_KEYS)
		if err != nil {
			continue
		}
		instances, err := key.ReadSubKeyNames(-1)
		_ = key.Close()
		if err != nil {
			continue
		}
		for _, candidate := range instances {
			if candidate == instance {
				return vendor + instanceSeparator + instance, true
			}
		}
	}
	return "", false
}
