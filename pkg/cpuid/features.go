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
// https://www.amd.com/system/files/TechDocs/40332.pdf
// https://github.com/anrieff/libcpuid

import "strings"

const (
	leafVendor      uint32 = 0x00000000
	leafBasic1      uint32 = 0x00000001
	leafBasic7      uint32 = 0x00000007
	leafMaxExtended uint32 = 0x80000000
	leafExtended1   uint32 = 0x80000001
	leafExtended7   uint32 = 0x80000007
)

type featureRegister uint8

const (
	registerEAX featureRegister = iota
	registerEBX
	registerECX
	registerEDX
)

type featureGroup uint8

const (
	groupSIMD featureGroup = iota
	groupCrypto
	groupVirtualization
	groupOther
)

type featureEntry struct {
	leaf     uint32
	register featureRegister
	bit      uint8
	name     string
	group    featureGroup
}

type featureReader func(leaf, subleaf uint32) Registers

type featureLeaves struct {
	basic1    Registers
	basic7    Registers
	extended1 Registers
	extended7 Registers
}

var featureTable = []featureEntry{
	{
		leaf:     leafBasic1,
		register: registerEDX,
		bit:      23,
		name:     "MMX",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerEDX,
		bit:      22,
		name:     "(+)",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerEDX,
		bit:      31,
		name:     "3DNOW!",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerEDX,
		bit:      30,
		name:     "(+)",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerEDX,
		bit:      25,
		name:     "SSE(1",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerEDX,
		bit:      26,
		name:     "2",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      0,
		name:     "3",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      9,
		name:     "3S",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      19,
		name:     "4.1",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      20,
		name:     "4.2",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerECX,
		bit:      6,
		name:     "4A",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerEDX,
		bit:      25,
		name:     ")",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerECX,
		bit:      11,
		name:     "XOP",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      28,
		name:     "AVX(1",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic7,
		register: registerEBX,
		bit:      5,
		name:     "2",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic7,
		register: registerEBX,
		bit:      16,
		name:     "512",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      28,
		name:     ")",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      12,
		name:     "FMA(3",
		group:    groupSIMD,
	},
	{
		leaf:     leafExtended1,
		register: registerECX,
		bit:      16,
		name:     "4",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      12,
		name:     ")",
		group:    groupSIMD,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      25,
		name:     "AES",
		group:    groupCrypto,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      1,
		name:     "CLMUL",
		group:    groupCrypto,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      30,
		name:     "RdRand",
		group:    groupCrypto,
	},
	{
		leaf:     leafBasic7,
		register: registerEBX,
		bit:      29,
		name:     "SHA",
		group:    groupCrypto,
	},
	{
		leaf:     leafBasic7,
		register: registerEBX,
		bit:      2,
		name:     "SGX",
		group:    groupCrypto,
	},
	{
		leaf:     leafBasic1,
		register: registerECX,
		bit:      5,
		name:     "VT-x",
		group:    groupVirtualization,
	},
	{
		leaf:     leafExtended1,
		register: registerECX,
		bit:      2,
		name:     "AMD-V",
		group:    groupVirtualization,
	},
	{
		leaf:     leafExtended1,
		register: registerEDX,
		bit:      29,
		name:     "x86-64",
		group:    groupOther,
	},
}

func InstructionSet(threads, cores int) string {
	if CurrentArchitecture() != ArchitectureX86 {
		return ""
	}
	return instructionSet(threads, cores, DetectVendor(), readLeaf)
}

func instructionSet(threads, cores int, vendor Vendor, read featureReader) string {
	leaves := readFeatureLeaves(read)
	var value strings.Builder
	if cores < threads {
		if vendor == VendorIntel {
			value.WriteString("HT")
		} else {
			value.WriteString("SMT")
		}
	}
	for _, feature := range featureTable {
		registers := leaves.forLeaf(feature.leaf)
		if registers.registerValue(feature.register)>>feature.bit&1 == 0 {
			continue
		}
		if value.Len() > 0 && feature.name[0] != '(' && feature.name[0] != ')' {
			value.WriteString(", ")
		}
		value.WriteString(feature.name)
	}
	return value.String()
}

func readFeatureLeaves(read featureReader) featureLeaves {
	var leaves featureLeaves
	basic := read(leafVendor, 0).EAX
	extended := read(leafMaxExtended, 0).EAX
	if basic >= leafBasic1 {
		leaves.basic1 = read(leafBasic1, 0)
	}
	if basic >= leafBasic7 {
		leaves.basic7 = read(leafBasic7, 0)
	}
	if extended >= leafExtended1 {
		leaves.extended1 = read(leafExtended1, 0)
	}
	if extended >= leafExtended7 {
		leaves.extended7 = read(leafExtended7, 0)
	}
	return leaves
}

func (leaves featureLeaves) forLeaf(leaf uint32) Registers {
	switch leaf {
	case leafBasic1:
		return leaves.basic1
	case leafBasic7:
		return leaves.basic7
	case leafExtended1:
		return leaves.extended1
	case leafExtended7:
		return leaves.extended7
	default:
		return Registers{}
	}
}

func (registers Registers) registerValue(register featureRegister) uint32 {
	switch register {
	case registerEAX:
		return registers.EAX
	case registerEBX:
		return registers.EBX
	case registerECX:
		return registers.ECX
	case registerEDX:
		return registers.EDX
	default:
		return 0
	}
}
