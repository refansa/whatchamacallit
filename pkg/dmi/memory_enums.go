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

// Reference documentation:
// https://www.dmtf.org/sites/default/files/standards/documents/DSP0134_3.8.0.pdf

package dmi

import (
	"fmt"
	"strings"
)

var memoryTypes = map[byte]string{
	0x01: "Other",
	0x02: "Unknown",
	0x03: "DRAM",
	0x04: "EDRAM",
	0x05: "VRAM",
	0x06: "SRAM",
	0x07: "RAM",
	0x08: "ROM",
	0x09: "FLASH",
	0x0A: "EEPROM",
	0x0B: "FEPROM",
	0x0C: "EPROM",
	0x0D: "CDRAM",
	0x0E: "3DRAM",
	0x0F: "SDRAM",
	0x10: "SGRAM",
	0x11: "RDRAM",
	0x12: "DDR",
	0x13: "DDR2",
	0x14: "DDR2 FB-DIMM",
	0x18: "DDR3",
	0x19: "FBD2",
	0x1A: "DDR4",
	0x1B: "LPDDR",
	0x1C: "LPDDR2",
	0x1D: "LPDDR3",
	0x1E: "LPDDR4",
	0x1F: "Logical non-volatile device",
	0x20: "HBM",
	0x21: "HBM2",
	0x22: "DDR5",
	0x23: "LPDDR5",
	0x24: "HBM3",
}

func MemoryTypeName(value byte) string {
	if name, ok := memoryTypes[value]; ok {
		return name
	}
	return fmt.Sprintf("0x%X", value)
}

var memoryTypeDetails = []struct {
	bit  uint
	name string
}{
	{
		1,
		"Other",
	},
	{
		2,
		"Unknown",
	},
	{
		3,
		"Fast-paged",
	},
	{
		4,
		"Static column",
	},
	{
		5,
		"Pseudo-static",
	},
	{
		6,
		"RAMBus",
	},
	{
		7,
		"Synchronous",
	},
	{
		8,
		"Non-volatile",
	},
	{
		9,
		"Unbuffered",
	},
	{
		10,
		"Buffered",
	},
	{
		11,
		"Cached",
	},
}

func MemoryTypeDetail(detail uint16) string {
	parts := make([]string, 0, len(memoryTypeDetails))
	for _, entry := range memoryTypeDetails {
		if detail&(1<<entry.bit) != 0 {
			parts = append(parts, entry.name)
		}
	}
	return strings.Join(parts, " ")
}
