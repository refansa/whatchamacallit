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

package cpuusage

// Reference documentation:
// https://man7.org/linux/man-pages/man5/proc_stat.5.html
// https://www.kernel.org/doc/html/latest/filesystems/proc.html

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

const (
	procStatPath   = "/proc/stat"
	cpuLinePrefix  = "cpu "
	statFieldCount = 8
	statUser       = 0
	statNice       = 1
	statSystem     = 2
	statIdle       = 3
	statIrq        = 5
	statSoftirq    = 6
)

func readCounters() (Counters, error) {
	data, err := os.ReadFile(procStatPath)
	if err != nil {
		return Counters{}, err
	}
	return parseStat(string(data))
}

func parseStat(data string) (Counters, error) {
	for _, line := range strings.Split(data, "\n") {
		if !strings.HasPrefix(line, cpuLinePrefix) {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(line, cpuLinePrefix))
		if len(fields) < statFieldCount {
			return Counters{}, errors.New("short cpu stat line")
		}
		values := make([]uint64, statFieldCount)
		for index := range values {
			value, err := strconv.ParseUint(fields[index], 10, 64)
			if err != nil {
				return Counters{}, err
			}
			values[index] = value
		}
		busy := values[statUser] + values[statNice] + values[statSystem] + values[statIrq] + values[statSoftirq]
		return Counters{
			Busy:  busy,
			Total: busy + values[statIdle],
		}, nil
	}
	return Counters{}, errors.New("no cpu stat line")
}
