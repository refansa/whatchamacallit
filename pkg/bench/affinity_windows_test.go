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
	"math/bits"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-group_affinity
// https://learn.microsoft.com/en-us/windows/win32/api/winbase/nf-winbase-getthreadgroupaffinity

type groupAffinity struct {
	Mask     uintptr
	Group    uint16
	Reserved [3]uint16
}

func TestPinWorkerSetsSingleCPUMask(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	thread := windows.CurrentThread()
	getGroupAffinity := kernel.NewProc("GetThreadGroupAffinity")
	readMask := func() uintptr {
		var affinity groupAffinity
		ret, _, callErr := getGroupAffinity.Call(uintptr(thread), uintptr(unsafe.Pointer(&affinity)))
		if ret == 0 {
			t.Fatalf("GetThreadGroupAffinity: %v", callErr)
		}
		return affinity.Mask
	}
	readMask()
	if err := pinWorker(0); err != nil {
		t.Skipf("affinity unavailable: %v", err)
	}
	mask := readMask()
	if bits.OnesCount(uint(mask)) != 1 {
		t.Fatalf("mask = %#x, want a single CPU bit", mask)
	}
}
