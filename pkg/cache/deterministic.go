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

// decodeDeterministic decodes one deterministic cache-parameter leaf into a
// slice of cache levels.
//
// It reads subleaves from zero upward and stops at the first record whose cache
// type is zero. Each record supplies:
//
//   - type and depth from EAX
//   - line size, partitions, and ways from EBX
//   - sets from ECX
//   - the sharing count from EAX
//
// Size is ways times partitions times line size times sets. Instances are the
// logical CPU count divided by the sharing count, with a minimum of one.
// Records with an unknown type or a depth outside the supported range are
// skipped.
func decodeDeterministic(leaves LeafSource, leaf uint32, logicalCPUs int) []Level {
	levels := make([]Level, 0, maximumCacheDepth)
	for subleaf := uint32(0); subleaf < deterministicMaxSubleaves; subleaf++ {
		registers := leaves.Leaf(leaf, subleaf)
		cacheType := registers.EAX & deterministicTypeMask
		if cacheType == deterministicTypeNone {
			break
		}
		kind, ok := cacheKind(cacheType)
		if !ok {
			continue
		}
		depth := int((registers.EAX & deterministicLevelMask) >> deterministicLevelShift)
		if depth < minimumCacheDepth || depth > maximumCacheDepth {
			continue
		}
		lineSize := int(registers.EBX&deterministicLineMask) + 1
		partitions := int((registers.EBX&deterministicPartitionMask)>>deterministicPartitionShift) + 1
		ways := int((registers.EBX&deterministicWaysMask)>>deterministicWaysShift) + 1
		sets := int(registers.ECX) + 1
		sharing := int((registers.EAX&deterministicSharingMask)>>deterministicSharingShift) + 1
		levels = append(levels, Level{
			Depth:     depth,
			Kind:      kind,
			SizeKB:    ways * partitions * lineSize * sets / bytesPerKB,
			Instances: cacheInstances(logicalCPUs, sharing),
			Assoc:     ways,
			LineSize:  lineSize,
		})
	}
	return levels
}

func cacheKind(cacheType uint32) (Kind, bool) {
	switch cacheType {
	case deterministicTypeData:
		return Data, true
	case deterministicTypeInstruction:
		return Instruction, true
	case deterministicTypeUnified:
		return Unified, true
	default:
		return Data, false
	}
}

func cacheInstances(logicalCPUs, sharing int) int {
	if sharing <= 0 {
		return 1
	}
	instances := logicalCPUs / sharing
	if instances < 1 {
		return 1
	}
	return instances
}
