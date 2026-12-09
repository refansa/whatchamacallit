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
// https://www.kernel.org/doc/html/latest/abi/testing/sysfs-devices-system-cpu.html
// https://www.kernel.org/doc/html/latest/admin-guide/cputopology.html

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const (
	sysfsCacheRoot   = "/sys/devices/system/cpu/cpu0/cache"
	cacheIndexGlob   = "index*"
	cacheLevelFile   = "level"
	cacheTypeFile    = "type"
	cacheSizeFile    = "size"
	cacheLineFile    = "coherency_line_size"
	cacheAssocFile   = "ways_of_associativity"
	cacheSharedFile  = "shared_cpu_list"
	cacheSizeKilo    = "K"
	cacheSizeMega    = "M"
	cacheDataLabel   = "Data"
	cacheInstruction = "Instruction"
	cacheUnified     = "Unified"
)

func ReadSysfs(root string) ([]Level, error) {
	entries, err := filepath.Glob(filepath.Join(root, cacheIndexGlob))
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)
	levels := make([]Level, 0, len(entries))
	for _, entry := range entries {
		value, err := readSysfsLevel(entry, runtime.NumCPU())
		if err != nil {
			return nil, err
		}
		levels = append(levels, value)
	}
	if len(levels) == 0 {
		return nil, errors.New("no cache entries")
	}
	return levels, nil
}

func WithSysfsInstances(levels []Level, sysfs []Level) []Level {
	for index := range levels {
		for _, candidate := range sysfs {
			if levels[index].Depth != candidate.Depth || levels[index].Kind != candidate.Kind {
				continue
			}
			if candidate.Instances > 0 {
				levels[index].Instances = candidate.Instances
			}
			break
		}
	}
	return levels
}

func readSysfsLevel(path string, logicalCPUs int) (Level, error) {
	depth, err := readSysfsInt(path, cacheLevelFile)
	if err != nil {
		return Level{}, err
	}
	kind, err := readSysfsKind(path)
	if err != nil {
		return Level{}, err
	}
	sizeKB, err := readSysfsSize(path)
	if err != nil {
		return Level{}, err
	}
	lineSize, err := readSysfsInt(path, cacheLineFile)
	if err != nil {
		return Level{}, err
	}
	associativity, err := readSysfsInt(path, cacheAssocFile)
	if err != nil {
		return Level{}, err
	}
	shared, err := readSysfsShared(path)
	if err != nil {
		return Level{}, err
	}
	return Level{
		Depth:     depth,
		Kind:      kind,
		SizeKB:    sizeKB,
		Instances: cacheInstances(logicalCPUs, shared),
		Assoc:     associativity,
		LineSize:  lineSize,
	}, nil
}

func readSysfsKind(path string) (Kind, error) {
	data, err := os.ReadFile(filepath.Join(path, cacheTypeFile))
	if err != nil {
		return Data, err
	}
	switch strings.TrimSpace(string(data)) {
	case cacheDataLabel:
		return Data, nil
	case cacheInstruction:
		return Instruction, nil
	case cacheUnified:
		return Unified, nil
	default:
		return Data, errors.New("unknown cache type")
	}
}

func readSysfsSize(path string) (int, error) {
	data, err := os.ReadFile(filepath.Join(path, cacheSizeFile))
	if err != nil {
		return 0, err
	}
	text := strings.TrimSpace(string(data))
	if strings.HasSuffix(text, cacheSizeMega) {
		value, err := strconv.Atoi(strings.TrimSuffix(text, cacheSizeMega))
		if err != nil {
			return 0, err
		}
		return value * bytesPerKB, nil
	}
	value, err := strconv.Atoi(strings.TrimSuffix(text, cacheSizeKilo))
	if err != nil {
		return 0, err
	}
	return value, nil
}

func readSysfsShared(path string) (int, error) {
	data, err := os.ReadFile(filepath.Join(path, cacheSharedFile))
	if err != nil {
		return 0, err
	}
	return sharedCount(strings.TrimSpace(string(data))), nil
}

func readSysfsInt(path, name string) (int, error) {
	data, err := os.ReadFile(filepath.Join(path, name))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}

func sharedCount(list string) int {
	if list == "" {
		return 1
	}
	count := 0
	for _, part := range strings.Split(list, ",") {
		rangeParts := strings.SplitN(strings.TrimSpace(part), "-", 2)
		first, err := strconv.Atoi(rangeParts[0])
		if err != nil {
			continue
		}
		if len(rangeParts) == 1 {
			count++
			continue
		}
		last, err := strconv.Atoi(rangeParts[1])
		if err != nil {
			continue
		}
		count += last - first + 1
	}
	if count < 1 {
		return 1
	}
	return count
}
