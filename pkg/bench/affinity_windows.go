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

package bench

import (
	"errors"

	"golang.org/x/sys/windows"
)

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-setthreadaffinitymask
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getactiveprocessorcount

const kernelName = "kernel32.dll"

var (
	errNoWorkerCPU = errors.New("no CPU is available for this worker")
	kernel         = windows.NewLazySystemDLL(kernelName)
	setAffinity    = kernel.NewProc("SetThreadAffinityMask")
)

func pinWorker(worker int) error {
	thread := windows.CurrentThread()
	if uint32(worker) >= windows.GetActiveProcessorCount(windows.ALL_PROCESSOR_GROUPS) {
		return errNoWorkerCPU
	}
	mask := uintptr(1) << uint(worker)
	ret, _, callErr := setAffinity.Call(uintptr(thread), mask)
	if ret == 0 {
		return callErr
	}
	return nil
}
