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

package dmi

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-baseboard
// https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-bios
// https://learn.microsoft.com/en-us/windows/win32/cimwin32prov/win32-physicalmemory
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/example-creating-a-wmi-application
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/swbemlocator
// https://learn.microsoft.com/en-us/windows/win32/wmisdk/swbemservices-execquery
// https://learn.microsoft.com/en-us/windows/win32/api/combaseapi/nf-combaseapi-coinitializeex
// https://learn.microsoft.com/en-us/windows/win32/seccrypto/common-hresult-values

import (
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

const (
	wmiNamespace     = "root\\cimv2"
	wmiLocatorProgID = "WbemScripting.SWbemLocator"
	wmiEnumProperty  = "_NewEnum"
	wmiBatch         = 1
	comSFalse        = 0x00000001
	bytesPerMegabyte = 1024 * 1024
	cimDateLength    = 14
	cimDateLayout    = "20060102150405"
	biosDateLayout   = "01/02/2006"
	baseBoardQuery   = "SELECT Manufacturer, Product, Version FROM Win32_BaseBoard"
	biosQuery        = "SELECT Manufacturer, SMBIOSBIOSVersion, ReleaseDate FROM Win32_BIOS"
	memoryQuery      = "SELECT Manufacturer, PartNumber, DeviceLocator, BankLabel, Capacity, Speed, ConfiguredClockSpeed, SMBIOSMemoryType FROM Win32_PhysicalMemory"
)

var (
	errWMILocator      = errors.New("wmi: locator unavailable")
	errWMINoDispatch   = errors.New("wmi: result is not a dispatch")
	errWMINoEnumerator = errors.New("wmi: enumerator unavailable")
)

type wmiRow map[string]any

func FallbackBoard() (Board, bool) {
	rows, err := queryRows(baseBoardQuery, "Manufacturer", "Product", "Version")
	if err != nil || len(rows) == 0 {
		return Board{}, false
	}
	row := rows[0]
	return Board{
		Manufacturer: wmiString(row, "Manufacturer"),
		Model:        wmiString(row, "Product"),
		Revision:     wmiString(row, "Version"),
	}, true
}

func FallbackBIOS() (BIOS, bool) {
	rows, err := queryRows(biosQuery, "Manufacturer", "SMBIOSBIOSVersion", "ReleaseDate")
	if err != nil || len(rows) == 0 {
		return BIOS{}, false
	}
	row := rows[0]
	return BIOS{
		Vendor:  wmiString(row, "Manufacturer"),
		Version: wmiString(row, "SMBIOSBIOSVersion"),
		Date:    wmiDate(wmiString(row, "ReleaseDate")),
	}, true
}

func FallbackMemory() ([]MemoryDevice, bool) {
	rows, err := queryRows(
		memoryQuery,
		"Manufacturer",
		"PartNumber",
		"DeviceLocator",
		"BankLabel",
		"Capacity",
		"Speed",
		"ConfiguredClockSpeed",
		"SMBIOSMemoryType",
	)
	if err != nil || len(rows) == 0 {
		return nil, false
	}
	devices := make([]MemoryDevice, 0, len(rows))
	for _, row := range rows {
		capacity := wmiUint(row, "Capacity")
		if capacity == 0 {
			continue
		}
		devices = append(devices, MemoryDevice{
			Locator:         wmiString(row, "DeviceLocator"),
			BankLocator:     wmiString(row, "BankLabel"),
			Manufacturer:    wmiString(row, "Manufacturer"),
			PartNumber:      wmiString(row, "PartNumber"),
			Type:            byte(wmiUint(row, "SMBIOSMemoryType")),
			SizeMB:          capacity / bytesPerMegabyte,
			SizeKnown:       true,
			ConfiguredSpeed: uint16(wmiUint(row, "ConfiguredClockSpeed")),
			MaximumSpeed:    uint16(wmiUint(row, "Speed")),
		})
	}
	if len(devices) == 0 {
		return nil, false
	}
	return devices, true
}

func queryRows(query string, fields ...string) ([]wmiRow, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED); err != nil && !isSFalse(err) {
		return nil, fmt.Errorf("wmi: initialize: %w", err)
	}
	defer ole.CoUninitialize()

	unknown, err := oleutil.CreateObject(wmiLocatorProgID)
	if err != nil {
		return nil, fmt.Errorf("wmi: locator: %w", err)
	}
	if unknown == nil {
		return nil, errWMILocator
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, fmt.Errorf("wmi: dispatch: %w", err)
	}
	defer locator.Release()

	serviceRaw, err := oleutil.CallMethod(locator, "ConnectServer", nil, wmiNamespace)
	if err != nil {
		return nil, fmt.Errorf("wmi: connect: %w", err)
	}
	defer clearVariant(serviceRaw)
	service := serviceRaw.ToIDispatch()
	if service == nil {
		return nil, errWMINoDispatch
	}
	defer service.Release()

	resultRaw, err := oleutil.CallMethod(service, "ExecQuery", query)
	if err != nil {
		return nil, fmt.Errorf("wmi: query: %w", err)
	}
	defer clearVariant(resultRaw)
	result := resultRaw.ToIDispatch()
	if result == nil {
		return nil, errWMINoDispatch
	}
	defer result.Release()

	enumProperty, err := result.GetProperty(wmiEnumProperty)
	if err != nil {
		return nil, fmt.Errorf("wmi: enumerator: %w", err)
	}
	defer clearVariant(enumProperty)
	enumUnknown := enumProperty.ToIUnknown()
	if enumUnknown == nil {
		return nil, errWMINoEnumerator
	}
	enum, err := enumUnknown.IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return nil, fmt.Errorf("wmi: enum: %w", err)
	}
	if enum == nil {
		return nil, errWMINoEnumerator
	}
	defer enum.Release()

	rows := make([]wmiRow, 0, wmiBatch)
	for {
		itemRaw, length, err := enum.Next(wmiBatch)
		if err != nil {
			if isSFalse(err) {
				break
			}
			return nil, fmt.Errorf("wmi: next: %w", err)
		}
		if length == 0 {
			break
		}
		row, rowErr := rowFromVariant(&itemRaw, fields)
		clearVariant(&itemRaw)
		if rowErr != nil {
			return nil, rowErr
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func rowFromVariant(item *ole.VARIANT, fields []string) (wmiRow, error) {
	dispatch := item.ToIDispatch()
	if dispatch == nil {
		return nil, errWMINoDispatch
	}
	defer dispatch.Release()

	row := make(wmiRow, len(fields))
	for _, field := range fields {
		property, err := oleutil.GetProperty(dispatch, field)
		if err != nil {
			continue
		}
		row[field] = property.Value()
		clearVariant(property)
	}
	return row, nil
}

func wmiString(row wmiRow, field string) string {
	text, ok := row[field].(string)
	if !ok {
		return ""
	}
	return strings.TrimSpace(text)
}

func wmiUint(row wmiRow, field string) uint64 {
	switch value := row[field].(type) {
	case uint64:
		return value
	case uint32:
		return uint64(value)
	case uint16:
		return uint64(value)
	case int64:
		if value > 0 {
			return uint64(value)
		}
	case int32:
		if value > 0 {
			return uint64(value)
		}
	case int:
		if value > 0 {
			return uint64(value)
		}
	case string:
		parsed, err := strconv.ParseUint(value, 10, 64)
		if err == nil {
			return parsed
		}
	}
	return 0
}

func wmiDate(value string) string {
	if len(value) < cimDateLength {
		return ""
	}
	parsed, err := time.Parse(cimDateLayout, value[:cimDateLength])
	if err != nil {
		return ""
	}
	return parsed.Format(biosDateLayout)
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
