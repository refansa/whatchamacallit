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

package dmi

// Reference documentation:
// https://www.dmtf.org/sites/default/files/standards/documents/DSP0134_3.8.0.pdf

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
)

const (
	structureHeaderLength = 4
	structureTypeEnd      = 127
)

var ErrHelperUnavailable = errors.New("SMBIOS tables need the privileged helper")

type Structure struct {
	Type      byte
	Handle    uint16
	formatted []byte
	Strings   []string
	offset    int
}

func (s Structure) String(index byte) string {
	if index == 0 || int(index) > len(s.Strings) {
		return ""
	}
	return s.Strings[index-1]
}

type Table struct {
	Version    string
	Structures []Structure
}

func Parse(data []byte) (*Table, error) {
	structures, err := parseStructures(data)
	if err != nil {
		return nil, err
	}
	return &Table{
		Structures: structures,
	}, nil
}

func parseStructures(data []byte) ([]Structure, error) {
	structures := make([]Structure, 0, len(data)/32)
	offset := 0
	for offset < len(data) {
		if len(data)-offset < structureHeaderLength {
			return nil, errors.New("truncated structure header")
		}
		structureType := data[offset]
		length := int(data[offset+1])
		if length < structureHeaderLength || offset+length > len(data) {
			repaired, next, ok := repairStructure(data, structures, offset)
			if !ok {
				if length < structureHeaderLength {
					return nil, errors.New("invalid structure length")
				}
				return nil, errors.New("truncated structure")
			}
			structures = repaired
			offset = next
			continue
		}
		handle := binary.LittleEndian.Uint16(data[offset+2 : offset+4])
		strings, next, err := parseStrings(data, offset+length)
		if err != nil {
			repaired, nextOffset, ok := repairStructure(data, structures, offset)
			if !ok {
				return nil, err
			}
			structures = repaired
			offset = nextOffset
			continue
		}
		structures = append(structures, Structure{
			Type:      structureType,
			Handle:    handle,
			formatted: data[offset : offset+length],
			Strings:   strings,
			offset:    offset,
		})
		offset = next
		if structureType == structureTypeEnd {
			break
		}
	}
	return structures, nil
}

func repairStructure(data []byte, structures []Structure, failedOffset int) ([]Structure, int, bool) {
	if len(structures) == 0 {
		return structures, failedOffset, false
	}
	previous := structures[len(structures)-1]
	if len(previous.Strings) != 0 {
		return structures, failedOffset, false
	}
	start := previous.offset + len(previous.formatted)
	for end := start - 1; end >= previous.offset+structureHeaderLength; end-- {
		if end >= len(data) {
			continue
		}
		strings, next, err := parseStrings(data, end)
		if err != nil {
			continue
		}
		if !validStructureAt(data, next, previous.Handle) {
			continue
		}
		structures[len(structures)-1] = Structure{
			Type:      previous.Type,
			Handle:    previous.Handle,
			formatted: data[previous.offset:end],
			Strings:   strings,
			offset:    previous.offset,
		}
		return structures, next, true
	}
	return structures, failedOffset, false
}

func validStructureAt(data []byte, offset int, previousHandle uint16) bool {
	if offset < 0 || len(data)-offset < structureHeaderLength {
		return false
	}
	length := int(data[offset+1])
	if length < structureHeaderLength || offset+length > len(data) {
		return false
	}
	handle := binary.LittleEndian.Uint16(data[offset+2 : offset+4])
	if handle <= previousHandle {
		return false
	}
	_, _, err := parseStrings(data, offset+length)
	return err == nil
}

func parseStrings(data []byte, offset int) ([]string, int, error) {
	if offset >= len(data) {
		return nil, offset, errors.New("missing string terminator")
	}
	if data[offset] == 0 {
		offset++
		if offset < len(data) && data[offset] == 0 {
			offset++
		}
		return nil, offset, nil
	}

	values := make([]string, 0, 4)
	for {
		if offset >= len(data) {
			return nil, offset, errors.New("unterminated string")
		}
		end := offset
		for end < len(data) && data[end] != 0 {
			end++
		}
		if end >= len(data) {
			return nil, offset, errors.New("unterminated string")
		}
		values = append(values, string(data[offset:end]))
		offset = end + 1
		if offset >= len(data) {
			return values, offset, nil
		}
		if data[offset] == 0 {
			return values, offset + 1, nil
		}
	}
}

func (t *Table) first(structureType byte) (Structure, bool) {
	for _, structure := range t.Structures {
		if structure.Type == structureType {
			return structure, true
		}
	}
	return Structure{}, false
}

func (s Structure) field(offset int) byte {
	if offset >= len(s.formatted) {
		return 0
	}
	return s.formatted[offset]
}

func (s Structure) word(offset int) uint16 {
	if offset+1 >= len(s.formatted) {
		return 0
	}
	return binary.LittleEndian.Uint16(s.formatted[offset : offset+2])
}

func (s Structure) dword(offset int) uint32 {
	if offset+3 >= len(s.formatted) {
		return 0
	}
	return binary.LittleEndian.Uint32(s.formatted[offset : offset+4])
}

func (s Structure) has(offset int) bool {
	return offset < len(s.formatted)
}

type Board struct {
	Manufacturer string
	Model        string
	Revision     string
}

func (t *Table) Board() (Board, bool) {
	structure, ok := t.first(2)
	if !ok {
		return Board{}, false
	}
	return Board{
		Manufacturer: trimString(structure.String(structure.field(0x04))),
		Model:        trimString(structure.String(structure.field(0x05))),
		Revision:     trimString(structure.String(structure.field(0x06))),
	}, true
}

type Processor struct {
	Socket        string
	Manufacturer  string
	Version       string
	ExternalClock uint16
	MaxSpeed      uint16
	CurrentSpeed  uint16
}

func (t *Table) Processor() (Processor, bool) {
	structure, ok := t.first(4)
	if !ok {
		return Processor{}, false
	}
	return Processor{
		Socket:        trimString(structure.String(structure.field(0x04))),
		Manufacturer:  trimString(structure.String(structure.field(0x07))),
		Version:       trimString(structure.String(structure.field(0x10))),
		ExternalClock: structure.word(0x12),
		MaxSpeed:      structure.word(0x14),
		CurrentSpeed:  structure.word(0x16),
	}, true
}

const (
	memorySizeExtended = 0x7FFF
	memorySizeUnknown  = 0xFFFF
)

type MemoryDevice struct {
	Locator           string
	BankLocator       string
	Manufacturer      string
	PartNumber        string
	Type              byte
	TypeDetail        uint16
	RawSize           uint16
	SizeMB            uint64
	SizeKnown         bool
	Rank              uint8
	RankKnown         bool
	ConfiguredSpeed   uint16
	MaximumSpeed      uint16
	MinimumVoltage    uint16
	ConfiguredVoltage uint16
	MaximumVoltage    uint16
}

func (d *MemoryDevice) Occupied() bool {
	return d.RawSize != 0 || d.SizeKnown
}

func (t *Table) MemoryDevices() []MemoryDevice {
	devices := make([]MemoryDevice, 0, 4)
	for _, structure := range t.Structures {
		if structure.Type != 17 {
			continue
		}
		sizeMB, sizeKnown := memorySize(structure)
		rank, rankKnown := memoryRank(structure)
		devices = append(devices, MemoryDevice{
			Locator:           trimString(structure.String(structure.field(0x10))),
			BankLocator:       trimString(structure.String(structure.field(0x11))),
			Manufacturer:      trimString(structure.String(structure.field(0x17))),
			PartNumber:        trimString(structure.String(structure.field(0x1A))),
			Type:              structure.field(0x12),
			TypeDetail:        structure.word(0x13),
			RawSize:           structure.word(0x0C),
			SizeMB:            sizeMB,
			SizeKnown:         sizeKnown,
			Rank:              rank,
			RankKnown:         rankKnown,
			ConfiguredSpeed:   structure.word(0x20),
			MaximumSpeed:      structure.word(0x15),
			MinimumVoltage:    structure.word(0x22),
			ConfiguredVoltage: structure.word(0x26),
			MaximumVoltage:    structure.word(0x24),
		})
	}
	return devices
}

func trimString(value string) string {
	return strings.TrimSpace(value)
}

func memorySize(structure Structure) (uint64, bool) {
	raw := structure.word(0x0C)
	switch raw {
	case 0, memorySizeUnknown:
		return 0, false
	case memorySizeExtended:
		extended := structure.dword(0x1C)
		if extended == 0 {
			return 0, false
		}
		return uint64(extended), true
	}
	return uint64(raw), true
}

func memoryRank(structure Structure) (uint8, bool) {
	if !structure.has(0x1B) {
		return 0, false
	}
	return (structure.field(0x1B)&0xF0)>>4 + 1, true
}

func entryPointVersion(data []byte) string {
	var major, minor byte
	switch {
	case len(data) >= 9 && string(data[0:5]) == "_SM3_":
		major, minor = data[7], data[8]
	case len(data) >= 8 && string(data[0:4]) == "_SM_":
		major, minor = data[6], data[7]
	default:
		return ""
	}
	return fmt.Sprintf("%d.%d", major, minor)
}
