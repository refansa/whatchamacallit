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

package bench

import (
	"errors"

	"golang.org/x/sys/unix"
)

// Reference documentation:
// https://man7.org/linux/man-pages/man2/sched_setaffinity.2.html

const bitsPerWord = 64

var errNoWorkerCPU = errors.New("no CPU is available for this worker")

func pinWorker(worker int) error {
	var available unix.CPUSet
	if err := unix.SchedGetaffinity(0, &available); err != nil {
		return err
	}
	var mask unix.CPUSet
	seen := 0
	for cpu := range len(available) * bitsPerWord {
		if !available.IsSet(cpu) {
			continue
		}
		if seen == worker {
			mask.Set(cpu)
			break
		}
		seen++
	}
	if mask.Count() == 0 {
		return errNoWorkerCPU
	}
	return unix.SchedSetaffinity(0, &mask)
}
