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

package hwmon

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/example-creating-a-wmi-application
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/swbemlocator
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/swbemlocator-connectserver
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/swbemservices-execquery
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/wmi-classes
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/querying-wmi
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/wmi-error-constants
// https://learn.microsoft.com/en-us/windows/win32/api/combaseapi/nf-combaseapi-coinitializeex

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	wmiNamespace        = "root\\wmi"
	wmiLocatorProgID    = "WbemScripting.SWbemLocator"
	wmiEnumProperty     = "_NewEnum"
	thermalZoneQuery    = "SELECT CurrentTemperature FROM MSAcpi_ThermalZoneTemperature"
	thermalZoneField    = "CurrentTemperature"
	thermalZoneBatch    = 1
	maxThermalZoneValue = 1<<32 - 1
	comSFalse           = 0x00000001
	wbemNotSupported    = 0x8004100C
	wbemInvalidClass    = 0x80041010
)

var (
	errWMILocator       = errors.New("wmi: locator unavailable")
	errWMINoDispatch    = errors.New("wmi: result is not a dispatch")
	errWMINoEnumerator  = errors.New("wmi: enumerator unavailable")
	errTemperatureSign  = errors.New("wmi: negative temperature")
	errTemperatureRange = errors.New("wmi: temperature out of range")
	errTemperatureType  = errors.New("wmi: unsupported temperature type")
)

type thermalZone struct {
	CurrentTemperature uint32
}

func thermalZones() ([]thermalZone, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil && !isSFalse(err) {
		return nil, fmt.Errorf("hwmon: initialize: %w", err)
	}
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject(wmiLocatorProgID)
	if err != nil {
		return nil, fmt.Errorf("hwmon: locator: %w", err)
	}
	if unknown == nil {
		return nil, errWMILocator
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, fmt.Errorf("hwmon: dispatch: %w", err)
	}
	defer locator.Release()

	serviceRaw, err := oleutil.CallMethod(locator, "ConnectServer", nil, wmiNamespace)
	if err != nil {
		return nil, fmt.Errorf("hwmon: connect: %w", err)
	}
	defer clearVariant(serviceRaw)
	service := serviceRaw.ToIDispatch()
	if service == nil {
		return nil, errWMINoDispatch
	}
	defer service.Release()

	resultRaw, err := oleutil.CallMethod(service, "ExecQuery", thermalZoneQuery)
	if err != nil {
		if isMissingThermalClass(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("hwmon: query: %w", err)
	}
	defer clearVariant(resultRaw)
	result := resultRaw.ToIDispatch()
	if result == nil {
		return nil, errWMINoDispatch
	}
	defer result.Release()

	enumProperty, err := result.GetProperty(wmiEnumProperty)
	if err != nil {
		return nil, fmt.Errorf("hwmon: enumerator: %w", err)
	}
	defer clearVariant(enumProperty)
	enumUnknown := enumProperty.ToIUnknown()
	if enumUnknown == nil {
		return nil, errWMINoEnumerator
	}
	enum, err := enumUnknown.IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return nil, fmt.Errorf("hwmon: enum: %w", err)
	}
	if enum == nil {
		return nil, errWMINoEnumerator
	}
	defer enum.Release()

	zones := make([]thermalZone, 0, thermalZoneBatch)
	for {
		itemRaw, length, err := enum.Next(thermalZoneBatch)
		if err != nil {
			if isSFalse(err) || isMissingThermalClass(err) {
				break
			}
			return nil, fmt.Errorf("hwmon: next: %w", err)
		}
		if length == 0 {
			break
		}
		zone, zoneErr := thermalZoneFromVariant(&itemRaw)
		clearVariant(&itemRaw)
		if zoneErr != nil {
			return nil, zoneErr
		}
		zones = append(zones, zone)
	}
	return zones, nil
}

func thermalZoneFromVariant(item *ole.VARIANT) (thermalZone, error) {
	dispatch := item.ToIDispatch()
	if dispatch == nil {
		return thermalZone{}, errWMINoDispatch
	}
	defer dispatch.Release()

	property, err := oleutil.GetProperty(dispatch, thermalZoneField)
	if err != nil {
		return thermalZone{}, err
	}
	defer clearVariant(property)

	value, err := variantUint32(property)
	if err != nil {
		return thermalZone{}, err
	}
	return thermalZone{
		CurrentTemperature: value,
	}, nil
}

func variantUint32(value *ole.VARIANT) (uint32, error) {
	switch typed := value.Value().(type) {
	case uint32:
		return typed, nil
	case int32:
		if typed < 0 {
			return 0, errTemperatureSign
		}
		return uint32(typed), nil
	case uint64:
		if typed > maxThermalZoneValue {
			return 0, errTemperatureRange
		}
		return uint32(typed), nil
	case int64:
		if typed < 0 || typed > int64(maxThermalZoneValue) {
			return 0, errTemperatureRange
		}
		return uint32(typed), nil
	case uint:
		if uint64(typed) > maxThermalZoneValue {
			return 0, errTemperatureRange
		}
		return uint32(typed), nil
	case int:
		if typed < 0 || int64(typed) > int64(maxThermalZoneValue) {
			return 0, errTemperatureRange
		}
		return uint32(typed), nil
	default:
		return 0, errTemperatureType
	}
}

func isMissingThermalClass(err error) bool {
	var oleErr *ole.OleError
	if errors.As(err, &oleErr) {
		code := oleErr.Code()
		return code == wbemNotSupported || code == wbemInvalidClass
	}
	return false
}

func isSFalse(err error) bool {
	var oleError *ole.OleError
	if !errors.As(err, &oleError) {
		return false
	}
	return oleError.Code() == uintptr(comSFalse)
}

func clearVariant(value *ole.VARIANT) {
	_ = value.Clear()
}
