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
	"encoding/binary"
	"testing"
)

func cacheRelationRecord(level, assoc byte, line uint16, size uint32, cacheType uint32) []byte {
	buffer := make([]byte, cacheRelationHeaderSize)
	binary.LittleEndian.PutUint32(buffer[0:4], relationCache)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(cacheRelationHeaderSize))
	buffer[cacheRelationLevelOffset] = level
	buffer[cacheRelationAssocOffset] = assoc
	binary.LittleEndian.PutUint16(buffer[cacheRelationLineOffset:cacheRelationLineOffset+2], line)
	binary.LittleEndian.PutUint32(buffer[cacheRelationSizeOffset:cacheRelationSizeOffset+4], size)
	binary.LittleEndian.PutUint32(buffer[cacheRelationTypeOffset:cacheRelationTypeOffset+4], cacheType)
	return buffer
}

func TestParseCacheRelationships(t *testing.T) {
	data := append(
		cacheRelationRecord(1, 8, 64, 32768, cacheTypeData),
		cacheRelationRecord(1, 8, 64, 32768, cacheTypeData)...,
	)
	data = append(data, cacheRelationRecord(1, 8, 64, 32768, cacheTypeInstruction)...)
	data = append(data, cacheRelationRecord(2, 8, 64, 524288, cacheTypeUnified)...)

	levels, err := ParseCacheRelationships(data)
	if err != nil {
		t.Fatalf("ParseCacheRelationships returned %v", err)
	}
	if len(levels) != 4 {
		t.Fatalf("levels = %d", len(levels))
	}
	assertLevel(t, levels[0], Level{
		Depth:     1,
		Kind:      Data,
		SizeKB:    32,
		Instances: 2,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[2], Level{
		Depth:     1,
		Kind:      Instruction,
		SizeKB:    32,
		Instances: 1,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[3], Level{
		Depth:     2,
		Kind:      Unified,
		SizeKB:    512,
		Instances: 1,
		Assoc:     8,
		LineSize:  64,
	})
}

func TestParseCacheRelationshipsTruncated(t *testing.T) {
	if _, err := ParseCacheRelationships([]byte{
		0,
		0,
		0,
		0,
	}); err == nil {
		t.Error("expected an error for a truncated record")
	}
}
