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

package cpuid

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.felixcloutier.com/x86/cpuid

import "strings"

const (
	brandLeafStart = 0x80000002
	brandLeafCount = 3
	brandMaxLeaf   = brandLeafStart + brandLeafCount - 1
)

func Brand() (string, string) {
	if value := brandFromOS(); value != "" {
		return CleanBrand(value), value
	}
	raw := brandFromCPUID()
	return CleanBrand(raw), raw
}

func brandFromCPUID() string {
	if CurrentArchitecture() != ArchitectureX86 {
		return ""
	}
	if readLeaf(0x80000000, 0).EAX < brandMaxLeaf {
		return ""
	}
	var raw [brandLeafCount * 16]byte
	for index := range brandLeafCount {
		registers := readLeaf(brandLeafStart+uint32(index), 0)
		value := []uint32{
			registers.EAX,
			registers.EBX,
			registers.ECX,
			registers.EDX,
		}
		for word, register := range value {
			offset := index*16 + word*4
			raw[offset] = byte(register)
			raw[offset+1] = byte(register >> 8)
			raw[offset+2] = byte(register >> 16)
			raw[offset+3] = byte(register >> 24)
		}
	}
	return string(raw[:])
}

func CleanBrand(raw string) string {
	cleaned := strings.ReplaceAll(raw, "\x00", "")
	return strings.Join(strings.Fields(cleaned), " ")
}
