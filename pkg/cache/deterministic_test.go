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

import (
	"testing"

	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

func TestParseIntelDeterministic(t *testing.T) {
	leaves := fakeLeaves{
		leafKey(intelDeterministicCacheLeaf, 0): deterministicRecord(deterministicTypeData, 1, 8, 64, 64, 2),
		leafKey(intelDeterministicCacheLeaf, 1): deterministicRecord(deterministicTypeInstruction, 1, 8, 64, 64, 2),
		leafKey(intelDeterministicCacheLeaf, 2): deterministicRecord(deterministicTypeUnified, 2, 8, 1024, 64, 2),
		leafKey(intelDeterministicCacheLeaf, 3): deterministicRecord(deterministicTypeUnified, 3, 16, 8192, 64, 8),
	}

	levels, err := ParseWith(leaves, 8)
	if err != nil {
		t.Fatalf("ParseWith returned %v", err)
	}
	if len(levels) != 4 {
		t.Fatalf("levels = %d", len(levels))
	}
	assertLevel(t, levels[0], Level{
		Depth:     1,
		Kind:      Data,
		SizeKB:    32,
		Instances: 4,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[1], Level{
		Depth:     1,
		Kind:      Instruction,
		SizeKB:    32,
		Instances: 4,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[2], Level{
		Depth:     2,
		Kind:      Unified,
		SizeKB:    512,
		Instances: 4,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[3], Level{
		Depth:     3,
		Kind:      Unified,
		SizeKB:    8192,
		Instances: 1,
		Assoc:     16,
		LineSize:  64,
	})
}

func TestParseNoCacheInformation(t *testing.T) {
	levels, err := ParseWith(fakeLeaves{}, 8)
	if err != nil {
		t.Fatalf("ParseWith returned %v", err)
	}
	if len(levels) != 0 {
		t.Errorf("levels = %v", levels)
	}
}

func TestParseAMDLegacy(t *testing.T) {
	leaves := fakeLeaves{
		leafKey(maxExtendedLeaf, 0): cpuidRegisters(legacyCacheLeafTwo),
		leafKey(legacyCacheLeafOne, 0): cpuidRegisters(
			legacyL1Record(64, 8, 32),
			legacyL1Record(64, 2, 64),
		),
		leafKey(legacyCacheLeafTwo, 0): cpuidRegisters(
			legacyL2Record(64, 8, 512),
			legacyL3Record(64, 8, 8),
		),
	}

	levels, err := ParseWith(leaves, 8)
	if err != nil {
		t.Fatalf("ParseWith returned %v", err)
	}
	if len(levels) != 4 {
		t.Fatalf("levels = %d", len(levels))
	}
	assertLevel(t, levels[0], Level{
		Depth:     1,
		Kind:      Data,
		SizeKB:    32,
		Instances: 8,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[1], Level{
		Depth:     1,
		Kind:      Instruction,
		SizeKB:    64,
		Instances: 8,
		Assoc:     2,
		LineSize:  64,
	})
	assertLevel(t, levels[2], Level{
		Depth:     2,
		Kind:      Unified,
		SizeKB:    512,
		Instances: 1,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[3], Level{
		Depth:     3,
		Kind:      Unified,
		SizeKB:    4096,
		Instances: 1,
		Assoc:     8,
		LineSize:  64,
	})
}

func cpuidRegisters(values ...uint32) cpuid.Registers {
	registers := cpuid.Registers{}
	if len(values) > 0 {
		registers.EAX = values[0]
	}
	if len(values) > 1 {
		registers.EBX = values[1]
	}
	return registers
}

func legacyL1Record(line, assoc, sizeKB uint32) uint32 {
	return line | assoc<<legacyL1AssocShift | sizeKB<<legacyL1SizeShift
}

func legacyL2Record(line, assoc, sizeKB uint32) uint32 {
	return line | assoc<<legacyL2AssocShift | sizeKB<<legacyL2SizeShift
}

func legacyL3Record(line, assoc, units uint32) uint32 {
	return line | assoc<<legacyL2AssocShift | units<<legacyL3SizeShift
}
