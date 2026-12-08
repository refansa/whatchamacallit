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
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getsystemfirmwaretable

import (
	"encoding/binary"
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

const (
	rsmbSignature       = 0x52534D42
	rawSMBIOSHeaderSize = 8
)

var getSystemFirmwareTable = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemFirmwareTable")

func Read() (*Table, error) {
	size, _, _ := getSystemFirmwareTable.Call(rsmbSignature, 0, 0, 0)
	if size == 0 {
		return nil, errors.New("SMBIOS firmware table unavailable")
	}
	buffer := make([]byte, size)
	written, _, callErr := getSystemFirmwareTable.Call(rsmbSignature, 0, uintptr(unsafe.Pointer(&buffer[0])), size)
	if written == 0 {
		return nil, callErr
	}
	if int(written) < len(buffer) {
		buffer = buffer[:written]
	}
	if len(buffer) < rawSMBIOSHeaderSize {
		return nil, errors.New("short SMBIOS firmware table")
	}
	length := int(binary.LittleEndian.Uint32(buffer[4:8]))
	data := buffer[rawSMBIOSHeaderSize:]
	if length < len(data) {
		data = data[:length]
	}
	table, err := Parse(data)
	if err != nil {
		return nil, err
	}
	table.Version = fmt.Sprintf("%d.%d", buffer[1], buffer[2])
	return table, nil
}

func FallbackBoard() (Board, bool) {
	return Board{}, false
}

func FallbackBIOS() (BIOS, bool) {
	return BIOS{}, false
}
