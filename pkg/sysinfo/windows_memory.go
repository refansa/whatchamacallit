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

package sysinfo

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-globalmemorystatusex

import (
	"syscall"
	"unsafe"
)

const percentScale = 100

type memoryStatusEx struct {
	length               uint32
	memoryLoad           uint32
	totalPhys            uint64
	availPhys            uint64
	totalPageFile        uint64
	availPageFile        uint64
	totalVirtual         uint64
	availVirtual         uint64
	availExtendedVirtual uint64
}

var globalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

func GetMemory() (Memory, error) {
	var status memoryStatusEx
	status.length = uint32(unsafe.Sizeof(status))
	result, _, callErr := globalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status)))
	if result == 0 {
		return Memory{}, callErr
	}
	used := status.totalPhys * uint64(status.memoryLoad) / percentScale
	swapTotal, swapUsed, swapKnown := swapFromPageFile(status)
	return Memory{
		Total:     status.totalPhys,
		Used:      used,
		Free:      status.availPhys,
		SwapTotal: swapTotal,
		SwapUsed:  swapUsed,
		SwapKnown: swapKnown,
	}, nil
}

func swapFromPageFile(status memoryStatusEx) (uint64, uint64, bool) {
	if status.totalPageFile <= status.totalPhys {
		return 0, 0, false
	}
	total := status.totalPageFile - status.totalPhys
	available := uint64(0)
	if status.availPageFile > status.availPhys {
		available = status.availPageFile - status.availPhys
	}
	used := uint64(0)
	if total > available {
		used = total - available
	}
	return total, used, true
}
