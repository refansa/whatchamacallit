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

import (
	"encoding/binary"
	"strconv"
	"testing"
)

type maskFixture struct {
	mask  uint64
	group uint16
}

func processorRecord(relationship uint32, groups []maskFixture) []byte {
	size := processorMaskOffset + len(groups)*groupMaskAlignment
	buffer := make([]byte, size)
	binary.LittleEndian.PutUint32(buffer[0:4], relationship)
	binary.LittleEndian.PutUint32(buffer[4:8], uint32(size))
	binary.LittleEndian.PutUint16(buffer[processorGroupCountOffset:processorGroupCountOffset+2], uint16(len(groups)))
	for index, group := range groups {
		start := processorMaskOffset + index*groupMaskAlignment
		writeMask(buffer[start:], group.mask)
		binary.LittleEndian.PutUint16(buffer[start+groupMaskAlignment-groupMaskFixedSize:], group.group)
	}
	return buffer
}

func processorRecordWithClass(relationship uint32, class byte, groups []maskFixture) []byte {
	buffer := processorRecord(relationship, groups)
	buffer[processorEfficiencyClassOffset] = class
	return buffer
}

func writeMask(data []byte, mask uint64) {
	if strconv.IntSize == 32 {
		binary.LittleEndian.PutUint32(data[:4], uint32(mask))
		return
	}
	binary.LittleEndian.PutUint64(data[:8], mask)
}

func TestParseProcessorRelationships(t *testing.T) {
	data := append(
		processorRecord(relationProcessorCore, []maskFixture{
			{
				mask:  0b11,
				group: 0,
			},
		}),
		processorRecord(relationProcessorCore, []maskFixture{
			{
				mask:  0b1,
				group: 1,
			},
		})...,
	)

	value, err := parseProcessorRelationships(data)
	if err != nil {
		t.Fatalf("parseProcessorRelationships returned %v", err)
	}
	if value.Cores != 2 || value.Threads != 3 {
		t.Errorf("topology = %+v", value)
	}
	if len(value.CoreOf) != 65 {
		t.Fatalf("CoreOf length = %d", len(value.CoreOf))
	}
	if value.CoreOf[0] != 0 || value.CoreOf[1] != 0 || value.CoreOf[64] != 1 {
		t.Errorf("CoreOf = %v", value.CoreOf)
	}
	if len(value.Types) != 1 || value.Types[0].Purpose != PurposeGeneral {
		t.Errorf("types = %+v", value.Types)
	}
}

func TestParseProcessorRelationshipsHybrid(t *testing.T) {
	data := append(
		processorRecordWithClass(relationProcessorCore, 0, []maskFixture{
			{
				mask:  0b1,
				group: 0,
			},
		}),
		processorRecordWithClass(relationProcessorCore, 0, []maskFixture{
			{
				mask:  0b10,
				group: 0,
			},
		})...,
	)
	data = append(
		data,
		processorRecordWithClass(relationProcessorCore, 1, []maskFixture{
			{
				mask:  0b100,
				group: 0,
			},
		})...,
	)

	value, err := parseProcessorRelationships(data)
	if err != nil {
		t.Fatalf("parseProcessorRelationships returned %v", err)
	}
	if len(value.Types) != 2 {
		t.Fatalf("types = %+v", value.Types)
	}
	performance := value.Types[0]
	if performance.Purpose != PurposePerformance || performance.Cores != 1 ||
		performance.Threads != 1 || performance.FirstCPU != 2 {
		t.Errorf("performance type = %+v", performance)
	}
	efficiency := value.Types[1]
	if efficiency.Purpose != PurposeEfficiency || efficiency.Cores != 2 ||
		efficiency.Threads != 2 || efficiency.FirstCPU != 0 {
		t.Errorf("efficiency type = %+v", efficiency)
	}
}

func TestParseProcessorPackages(t *testing.T) {
	data := append(
		processorRecord(relationProcessorCore, []maskFixture{
			{
				mask:  0b111,
				group: 0,
			},
		}),
		processorRecord(relationProcessorPackage, []maskFixture{
			{
				mask:  0b111,
				group: 0,
			},
		})...,
	)

	value, err := parseProcessorRelationships(data)
	if err != nil {
		t.Fatalf("parseProcessorRelationships returned %v", err)
	}
	if value.Sockets != 1 {
		t.Errorf("sockets = %d", value.Sockets)
	}
	if len(value.PackageOf) != 3 || value.PackageOf[2] != 0 {
		t.Errorf("PackageOf = %v", value.PackageOf)
	}
	if count := countRelationships(data, relationProcessorPackage); count != 1 {
		t.Errorf("package count = %d", count)
	}
}

func TestParseProcessorTruncated(t *testing.T) {
	if _, err := parseProcessorRelationships([]byte{
		1,
		0,
		0,
		0,
	}); err == nil {
		t.Error("expected an error for a truncated record")
	}
}
