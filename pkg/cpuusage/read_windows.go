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

package cpuusage

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getsystemtimes
// https://learn.microsoft.com/en-us/windows/win32/api/minwinbase/ns-minwinbase-filetime

import (
	"errors"
	"syscall"
	"unsafe"
)

const (
	kernel32DLL = "kernel32.dll"
)

var getSystemTimes = syscall.NewLazyDLL(kernel32DLL).NewProc("GetSystemTimes")

func readCounters() (Counters, error) {
	var idle fileTime
	var kernel fileTime
	var user fileTime
	ok, _, callErr := getSystemTimes.Call(
		uintptr(unsafe.Pointer(&idle)),
		uintptr(unsafe.Pointer(&kernel)),
		uintptr(unsafe.Pointer(&user)),
	)
	if ok == 0 {
		return Counters{}, callErr
	}
	idleTicks := fileTimeTicks(idle)
	kernelTicks := fileTimeTicks(kernel)
	userTicks := fileTimeTicks(user)
	total := kernelTicks + userTicks
	if total < idleTicks {
		return Counters{}, errors.New("invalid system time")
	}
	return Counters{
		Busy:  total - idleTicks,
		Total: total,
	}, nil
}
