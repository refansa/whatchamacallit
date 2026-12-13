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

package cache

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancecounter
// https://learn.microsoft.com/en-us/windows/win32/api/profileapi/nf-profileapi-queryperformancefrequency

import (
	"syscall"
	"time"
	"unsafe"
)

var (
	queryPerformanceCounter   = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceCounter")
	queryPerformanceFrequency = syscall.NewLazyDLL("kernel32.dll").NewProc("QueryPerformanceFrequency")
	performanceFrequency      = loadPerformanceFrequency()
)

func loadPerformanceFrequency() int64 {
	var value int64
	_, _, _ = queryPerformanceFrequency.Call(uintptr(unsafe.Pointer(&value)))
	return value
}

func pinCPU() func() {
	return func() {}
}

func cpuTime() time.Duration {
	if performanceFrequency <= 0 {
		return 0
	}
	var counter int64
	_, _, _ = queryPerformanceCounter.Call(uintptr(unsafe.Pointer(&counter)))
	seconds := counter / performanceFrequency
	remainder := counter % performanceFrequency
	return time.Duration(seconds)*time.Second + time.Duration(remainder*int64(time.Second)/performanceFrequency)
}
