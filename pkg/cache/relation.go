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
// https://learn.microsoft.com/en-us/windows/win32/api/sysinfoapi/nf-sysinfoapi-getlogicalprocessorinformationex
// https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-cache_relationship

import (
	"encoding/binary"
	"errors"
)

const (
	relationCache            = 2
	relationHeaderSize       = 8
	cacheRelationHeaderSize  = 40
	cacheRelationLevelOffset = 8
	cacheRelationAssocOffset = 9
	cacheRelationLineOffset  = 10
	cacheRelationSizeOffset  = 12
	cacheRelationTypeOffset  = 16
	cacheTypeUnified         = 0
	cacheTypeInstruction     = 1
	cacheTypeData            = 2
)

type relationKey struct {
	depth int
	kind  Kind
}

func ParseCacheRelationships(data []byte) ([]Level, error) {
	levels := make([]Level, 0, len(data)/cacheRelationHeaderSize)
	counts := make(map[relationKey]int, len(levels))
	for offset := 0; offset < len(data); {
		if offset+relationHeaderSize > len(data) {
			return nil, errors.New("truncated cache relation")
		}
		relationship := binary.LittleEndian.Uint32(data[offset : offset+4])
		size := int(binary.LittleEndian.Uint32(data[offset+4 : offset+relationHeaderSize]))
		if size < cacheRelationHeaderSize || offset+size > len(data) {
			return nil, errors.New("invalid cache relation size")
		}
		if relationship == relationCache {
			value, ok := cacheRelationLevel(data, offset)
			if ok {
				key := relationKey{
					depth: value.Depth,
					kind:  value.Kind,
				}
				counts[key]++
				value.Instances = counts[key]
				levels = append(levels, value)
			}
		}
		offset += size
	}
	for index := range levels {
		key := relationKey{
			depth: levels[index].Depth,
			kind:  levels[index].Kind,
		}
		levels[index].Instances = counts[key]
	}
	return levels, nil
}

func cacheRelationLevel(data []byte, offset int) (Level, bool) {
	depth := int(data[offset+cacheRelationLevelOffset])
	kind, ok := cacheRelationKind(binary.LittleEndian.Uint32(data[offset+cacheRelationTypeOffset : offset+cacheRelationTypeOffset+4]))
	if !ok {
		return Level{}, false
	}
	return Level{
		Depth:     depth,
		Kind:      kind,
		SizeKB:    int(binary.LittleEndian.Uint32(data[offset+cacheRelationSizeOffset:offset+cacheRelationSizeOffset+4])) / bytesPerKB,
		Instances: 0,
		Assoc:     int(data[offset+cacheRelationAssocOffset]),
		LineSize:  int(binary.LittleEndian.Uint16(data[offset+cacheRelationLineOffset : offset+cacheRelationLineOffset+2])),
	}, true
}

func cacheRelationKind(cacheType uint32) (Kind, bool) {
	switch cacheType {
	case cacheTypeData:
		return Data, true
	case cacheTypeInstruction:
		return Instruction, true
	case cacheTypeUnified:
		return Unified, true
	default:
		return Data, false
	}
}
