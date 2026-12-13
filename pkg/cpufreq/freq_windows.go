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

package cpufreq

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/powerbase/nf-powerbase-callntpowerinformation
// https://learn.microsoft.com/en-us/windows/win32/power/processor-power-information-str
// https://learn.microsoft.com/en-us/windows/win32/sysinfo/registry

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const (
	processorInformation    = 11
	powerProfilerDLL        = "powrprof.dll"
	processorRegistryPath   = `HARDWARE\DESCRIPTION\System\CentralProcessor`
	processorMHzValue       = "~MHz"
	liveFrequencyDetail     = "processor power information"
	registryFrequencyDetail = "registry"
)

type processorPowerInformation struct {
	Number           uint32
	MaxMhz           uint32
	CurrentMhz       uint32
	MhzLimit         uint32
	MaxIdleState     uint32
	CurrentIdleState uint32
}

var callNtPowerInformation = syscall.NewLazyDLL(powerProfilerDLL).NewProc("CallNtPowerInformation")

func Current(core int) (float64, string, error) {
	if value, ok := liveFrequency(core); ok {
		return float64(value), liveFrequencyDetail, nil
	}
	value, err := registryFrequency(core)
	if err != nil {
		return 0, "", err
	}
	return float64(value), registryFrequencyDetail, nil
}

func MinMax(core int) (float64, float64, error) {
	return 0, 0, errors.New("frequency range unavailable")
}

func liveFrequency(core int) (uint32, bool) {
	count := runtime.NumCPU()
	buffer := make([]processorPowerInformation, count)
	size := int(unsafe.Sizeof(processorPowerInformation{})) * count
	status, _, _ := callNtPowerInformation.Call(
		uintptr(processorInformation),
		0,
		0,
		uintptr(unsafe.Pointer(&buffer[0])),
		uintptr(size),
	)
	if status != 0 {
		return 0, false
	}
	for _, info := range buffer {
		if int(info.Number) == core && info.CurrentMhz > 0 {
			return info.CurrentMhz, true
		}
	}
	if core >= 0 && core < len(buffer) && buffer[core].CurrentMhz > 0 {
		return buffer[core].CurrentMhz, true
	}
	return 0, false
}

func registryFrequency(core int) (uint32, error) {
	path := fmt.Sprintf(`%s\%d`, processorRegistryPath, core)
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return 0, err
	}
	defer func() { _ = key.Close() }()
	value, _, err := key.GetIntegerValue(processorMHzValue)
	if err != nil {
		return 0, err
	}
	return uint32(value), nil
}
