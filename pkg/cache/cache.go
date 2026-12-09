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

package cache

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/ABI/testing/sysfs-devices-system-cpu

import (
	"runtime"

	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

const (
	intelDeterministicCacheLeaf = 0x00000004
	amdDeterministicCacheLeaf   = 0x8000001D
	legacyCacheLeafOne          = 0x80000005
	legacyCacheLeafTwo          = 0x80000006
	maxExtendedLeaf             = 0x80000000

	deterministicTypeMask        = 0x1F
	deterministicTypeNone        = 0
	deterministicTypeData        = 1
	deterministicTypeInstruction = 2
	deterministicTypeUnified     = 3
	deterministicLevelShift      = 5
	deterministicLevelMask       = 0xE0
	deterministicSharingMask     = 0x03FFC000
	deterministicSharingShift    = 14
	deterministicLineMask        = 0xFFF
	deterministicPartitionMask   = 0x3FF000
	deterministicPartitionShift  = 12
	deterministicWaysMask        = 0xFFC00000
	deterministicWaysShift       = 22
	deterministicMaxSubleaves    = 16

	minimumCacheDepth = 1
	maximumCacheDepth = 4
	bytesPerKB        = 1024
)

type Kind uint8

const (
	Data Kind = iota
	Instruction
	Unified
)

type Level struct {
	Depth     int
	Kind      Kind
	SizeKB    int
	Instances int
	Assoc     int
	LineSize  int
}

type LeafSource interface {
	Leaf(leaf, subleaf uint32) cpuid.Registers
}

type CPUID struct{}

func (CPUID) Leaf(leaf, subleaf uint32) cpuid.Registers {
	registers, _ := cpuid.Leaf(leaf, subleaf)
	return registers
}

func Parse(leaves LeafSource) ([]Level, error) {
	return ParseWith(leaves, runtime.NumCPU())
}

func ParseWith(leaves LeafSource, logicalCPUs int) ([]Level, error) {
	if levels := decodeDeterministic(leaves, intelDeterministicCacheLeaf, logicalCPUs); len(levels) > 0 {
		return levels, nil
	}
	maximum := leaves.Leaf(maxExtendedLeaf, 0).EAX
	if maximum >= amdDeterministicCacheLeaf {
		if levels := decodeDeterministic(leaves, amdDeterministicCacheLeaf, logicalCPUs); len(levels) > 0 {
			return levels, nil
		}
	}
	if maximum >= legacyCacheLeafTwo {
		if levels := decodeLegacy(leaves, logicalCPUs); len(levels) > 0 {
			return levels, nil
		}
	}
	return nil, nil
}
