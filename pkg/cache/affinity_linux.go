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

//go:build linux

package cache

// Reference documentation:
// https://man7.org/linux/man-pages/man2/sched_setaffinity.2.html
// https://man7.org/linux/man-pages/man2/sched_getaffinity.2.html
// https://man7.org/linux/man-pages/man2/clock_gettime.2.html

import (
	"strconv"
	"time"

	"golang.org/x/sys/unix"
)

func pinCPU() func() {
	var previous unix.CPUSet
	if err := unix.SchedGetaffinity(0, &previous); err != nil {
		return noRestore
	}
	selected := -1
	for cpu := 0; cpu < len(previous)*strconv.IntSize; cpu++ {
		if previous.IsSet(cpu) {
			selected = cpu
			break
		}
	}
	if selected < 0 {
		return noRestore
	}
	var single unix.CPUSet
	single.Set(selected)
	if err := unix.SchedSetaffinity(0, &single); err != nil {
		return noRestore
	}
	return func() {
		_ = unix.SchedSetaffinity(0, &previous)
	}
}

func cpuTime() time.Duration {
	var value unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_THREAD_CPUTIME_ID, &value); err != nil {
		return time.Duration(time.Now().UnixNano())
	}
	return time.Duration(value.Nano())
}

func noRestore() {}
