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
// https://www.amd.com/system/files/TechDocs/24594.pdf

const (
	legacyL1LineMask   = 0xFF
	legacyL1AssocMask  = 0xFF0000
	legacyL1AssocShift = 16
	legacyL1SizeMask   = 0xFF000000
	legacyL1SizeShift  = 24

	legacyL2LineMask   = 0xFF
	legacyL2AssocMask  = 0xF000
	legacyL2AssocShift = 12
	legacyL2SizeMask   = 0xFFFF0000
	legacyL2SizeShift  = 16

	legacyL3SizeMask  = 0xFFFC0000
	legacyL3SizeShift = 18
	legacyL3UnitKB    = 512
)

func decodeLegacy(leaves LeafSource, logicalCPUs int) []Level {
	l1 := leaves.Leaf(legacyCacheLeafOne, 0)
	l2 := leaves.Leaf(legacyCacheLeafTwo, 0)
	levels := make([]Level, 0, maximumCacheDepth)
	levels = appendLegacyL1(levels, Data, l1.EAX, logicalCPUs)
	levels = appendLegacyL1(levels, Instruction, l1.EBX, logicalCPUs)
	levels = appendLegacyL2(levels, l2.EAX)
	levels = appendLegacyL3(levels, l2.EBX)
	return levels
}

func appendLegacyL1(levels []Level, kind Kind, value uint32, logicalCPUs int) []Level {
	sizeKB := int((value & legacyL1SizeMask) >> legacyL1SizeShift)
	if sizeKB == 0 {
		return levels
	}
	return append(levels, Level{
		Depth:     1,
		Kind:      kind,
		SizeKB:    sizeKB,
		Instances: logicalCPUs,
		Assoc:     int((value & legacyL1AssocMask) >> legacyL1AssocShift),
		LineSize:  int(value & legacyL1LineMask),
	})
}

func appendLegacyL2(levels []Level, value uint32) []Level {
	sizeKB := int((value & legacyL2SizeMask) >> legacyL2SizeShift)
	if sizeKB == 0 {
		return levels
	}
	return append(levels, Level{
		Depth:     2,
		Kind:      Unified,
		SizeKB:    sizeKB,
		Instances: 1,
		Assoc:     int((value & legacyL2AssocMask) >> legacyL2AssocShift),
		LineSize:  int(value & legacyL2LineMask),
	})
}

func appendLegacyL3(levels []Level, value uint32) []Level {
	units := int((value & legacyL3SizeMask) >> legacyL3SizeShift)
	if units == 0 {
		return levels
	}
	return append(levels, Level{
		Depth:     3,
		Kind:      Unified,
		SizeKB:    units * legacyL3UnitKB,
		Instances: 1,
		Assoc:     int((value & legacyL2AssocMask) >> legacyL2AssocShift),
		LineSize:  int(value & legacyL2LineMask),
	})
}
