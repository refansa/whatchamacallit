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

package topology

// Reference documentation:
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
// https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-system_logical_processor_information_ex
// https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-processor_relationship
// https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-group_affinity

import (
	"encoding/binary"
	"errors"
	"math/bits"
	"sort"
	"strconv"
)

const (
	relationProcessorCore          = 0
	relationProcessorPackage       = 3
	recordHeaderSize               = 8
	processorHeaderSize            = 32
	processorEfficiencyClassOffset = 9
	processorGroupCountOffset      = 30
	processorMaskOffset            = 32
	groupMaskFixedSize             = 8
	groupMaskBits                  = 64
)

var groupMaskAlignment = strconv.IntSize/8 + groupMaskFixedSize

type groupMask struct {
	mask  uint64
	group uint16
}

type coreRecord struct {
	efficiency int
	threads    int
	first      int
}

func parseProcessorRelationships(data []byte) (Topology, error) {
	cores := 0
	packages := 0
	threads := 0
	coreOf := make(map[int]int)
	packageOf := make(map[int]int)
	records := make([]coreRecord, 0, 8)
	for offset := 0; offset < len(data); {
		relationship, size, err := recordHeader(data, offset)
		if err != nil {
			return Topology{}, err
		}
		switch relationship {
		case relationProcessorCore:
			masks, err := parseRecord(data, offset, size)
			if err != nil {
				return Topology{}, err
			}
			coreIndex := cores
			cores++
			record := coreRecord{
				efficiency: int(data[offset+processorEfficiencyClassOffset]),
				first:      -1,
			}
			for _, mask := range masks {
				count := bits.OnesCount64(mask.mask)
				threads += count
				record.threads += count
				assignMask(coreOf, mask, coreIndex)
				if count == 0 {
					continue
				}
				first := int(mask.group)*groupMaskBits + bits.TrailingZeros64(mask.mask)
				if record.first < 0 || first < record.first {
					record.first = first
				}
			}
			records = append(records, record)
		case relationProcessorPackage:
			masks, err := parseRecord(data, offset, size)
			if err != nil {
				return Topology{}, err
			}
			packageIndex := packages
			packages++
			for _, mask := range masks {
				assignMask(packageOf, mask, packageIndex)
			}
		}
		offset += size
	}
	if cores == 0 {
		return Topology{}, errors.New("no processor cores")
	}
	return Topology{
		Threads:   threads,
		Cores:     cores,
		Sockets:   packages,
		CoreOf:    flatten(coreOf),
		PackageOf: flatten(packageOf),
		Types:     coreKindTypes(records),
	}, nil
}

func coreKindTypes(records []coreRecord) []CoreType {
	groups := make(map[int]*CoreType, len(records))
	for _, record := range records {
		group, ok := groups[record.efficiency]
		if !ok {
			group = &CoreType{
				FirstCPU: record.first,
			}
			groups[record.efficiency] = group
		}
		group.Cores++
		group.Threads += record.threads
		if record.first >= 0 && (group.FirstCPU < 0 || record.first < group.FirstCPU) {
			group.FirstCPU = record.first
		}
	}
	classes := make([]int, 0, len(groups))
	for class := range groups {
		classes = append(classes, class)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(classes)))
	if len(classes) == 1 {
		group := groups[classes[0]]
		return []CoreType{
			{
				Purpose:  PurposeGeneral,
				Cores:    group.Cores,
				Threads:  group.Threads,
				FirstCPU: group.FirstCPU,
			},
		}
	}
	result := make([]CoreType, 0, len(classes))
	for position, class := range classes {
		group := groups[class]
		group.Purpose = PurposeEfficiency
		if position == 0 {
			group.Purpose = PurposePerformance
		}
		if position == len(classes)-1 && len(classes) > 2 {
			group.Purpose = PurposeLowPowerEfficiency
		}
		result = append(result, *group)
	}
	return result
}

func countRelationships(data []byte, relationship uint32) int {
	count := 0
	for offset := 0; offset < len(data); {
		value, size, err := recordHeader(data, offset)
		if err != nil {
			break
		}
		if value == relationship {
			count++
		}
		offset += size
	}
	return count
}

func recordHeader(data []byte, offset int) (uint32, int, error) {
	if offset+recordHeaderSize > len(data) {
		return 0, 0, errors.New("truncated logical processor record")
	}
	relationship := binary.LittleEndian.Uint32(data[offset : offset+4])
	size := int(binary.LittleEndian.Uint32(data[offset+4 : offset+recordHeaderSize]))
	if size < recordHeaderSize || offset+size > len(data) {
		return 0, 0, errors.New("invalid logical processor record size")
	}
	return relationship, size, nil
}

func parseRecord(data []byte, offset, size int) ([]groupMask, error) {
	if size < processorHeaderSize {
		return nil, errors.New("short processor record")
	}
	groupCount := int(binary.LittleEndian.Uint16(data[offset+processorGroupCountOffset : offset+processorGroupCountOffset+2]))
	if processorMaskOffset+groupCount*groupMaskAlignment > size {
		return nil, errors.New("truncated processor group mask")
	}
	masks := make([]groupMask, 0, groupCount)
	for index := 0; index < groupCount; index++ {
		start := offset + processorMaskOffset + index*groupMaskAlignment
		masks = append(masks, groupMask{
			mask:  readMask(data[start:]),
			group: binary.LittleEndian.Uint16(data[start+groupMaskAlignment-groupMaskFixedSize:]),
		})
	}
	return masks, nil
}

func readMask(data []byte) uint64 {
	if strconv.IntSize == 32 {
		return uint64(binary.LittleEndian.Uint32(data[:4]))
	}
	return binary.LittleEndian.Uint64(data[:8])
}

func assignMask(target map[int]int, mask groupMask, value int) {
	for bit := 0; bit < groupMaskBits; bit++ {
		if mask.mask&(uint64(1)<<bit) == 0 {
			continue
		}
		target[int(mask.group)*groupMaskBits+bit] = value
	}
}

func flatten(values map[int]int) []int {
	if len(values) == 0 {
		return nil
	}
	maximum := 0
	for index := range values {
		if index > maximum {
			maximum = index
		}
	}
	result := make([]int, maximum+1)
	for index, value := range values {
		result[index] = value
	}
	return result
}
