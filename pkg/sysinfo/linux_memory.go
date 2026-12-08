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

package sysinfo

// Reference documentation:
// https://man7.org/linux/man-pages/man5/proc_meminfo.5.html

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

const bytesPerKiB = 1024

func GetMemory() (Memory, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return Memory{}, err
	}
	defer file.Close()
	return parseMeminfo(file)
}

func parseMeminfo(r io.Reader) (Memory, error) {
	values := make(map[string]uint64)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		values[strings.TrimSuffix(fields[0], ":")] = value
	}
	if err := scanner.Err(); err != nil {
		return Memory{}, err
	}

	total, ok := values["MemTotal"]
	if !ok {
		return Memory{}, errors.New("MemTotal missing from /proc/meminfo")
	}
	free := values["MemFree"]
	buffers := values["Buffers"]
	cached := values["Cached"]
	available := values["MemAvailable"]
	swapTotal := values["SwapTotal"]
	swapFree := values["SwapFree"]
	swapUsed := uint64(0)
	if swapTotal > swapFree {
		swapUsed = swapTotal - swapFree
	}
	used := uint64(0)
	if available > 0 && available <= total {
		used = total - available
	} else if reclaimable := free + buffers + cached; total > reclaimable {
		used = total - reclaimable
	}
	return Memory{
		Total:        total * bytesPerKiB,
		Used:         used * bytesPerKiB,
		Free:         free * bytesPerKiB,
		Buffers:      buffers * bytesPerKiB,
		Cached:       cached * bytesPerKiB,
		BuffersKnown: true,
		CachedKnown:  true,
		SwapTotal:    swapTotal * bytesPerKiB,
		SwapUsed:     swapUsed * bytesPerKiB,
		SwapKnown:    true,
	}, nil
}
