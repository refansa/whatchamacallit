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

import (
	"encoding/binary"
	"strings"
	"testing"
)

type featureLeafKey struct {
	leaf    uint32
	subleaf uint32
}

type featureFixture map[featureLeafKey]Registers

func (fixture featureFixture) with(leaf, subleaf uint32, registers Registers) featureFixture {
	fixture[featureLeafKey{
		leaf:    leaf,
		subleaf: subleaf,
	}] = registers
	return fixture
}

func (fixture featureFixture) read(leaf, subleaf uint32) Registers {
	return fixture[featureLeafKey{
		leaf:    leaf,
		subleaf: subleaf,
	}]
}

func vendorRegisters(identifier string) Registers {
	bytes := []byte(identifier)
	return Registers{
		EBX: binary.LittleEndian.Uint32(bytes[0:4]),
		ECX: binary.LittleEndian.Uint32(bytes[8:12]),
		EDX: binary.LittleEndian.Uint32(bytes[4:8]),
	}
}

func withBit(registers Registers, register featureRegister, bit uint8) Registers {
	switch register {
	case registerEAX:
		registers.EAX |= 1 << bit
	case registerEBX:
		registers.EBX |= 1 << bit
	case registerECX:
		registers.ECX |= 1 << bit
	case registerEDX:
		registers.EDX |= 1 << bit
	}
	return registers
}

func withBits(registers Registers, register featureRegister, bits ...uint8) Registers {
	for _, bit := range bits {
		registers = withBit(registers, register, bit)
	}
	return registers
}

func fixtureVendor(fixture featureFixture) Vendor {
	registers := fixture.read(leafVendor, 0)
	return VendorFromString(vendorFromRegisters(registers.EBX, registers.ECX, registers.EDX))
}

func intelFeatureFixture() featureFixture {
	fixture := featureFixture{}
	vendor := vendorRegisters("GenuineIntel")
	fixture.with(leafVendor, 0, Registers{
		EAX: 0x0000000E,
		EBX: vendor.EBX,
		ECX: vendor.ECX,
		EDX: vendor.EDX,
	})
	fixture.with(leafMaxExtended, 0, Registers{
		EAX: 0x80000008,
	})
	basic1 := withBits(Registers{}, registerECX, 0, 1, 5, 9, 12, 19, 20, 25, 28, 30)
	basic1 = withBits(basic1, registerEDX, 23, 25, 26)
	fixture.with(leafBasic1, 0, basic1)
	fixture.with(leafBasic7, 0, withBits(Registers{}, registerEBX, 2, 5, 29))
	fixture.with(leafExtended1, 0, withBits(Registers{}, registerEDX, 29))
	fixture.with(leafExtended7, 0, withBits(Registers{}, registerEDX, 8))
	return fixture
}

func amdFeatureFixture() featureFixture {
	fixture := featureFixture{}
	vendor := vendorRegisters("AuthenticAMD")
	fixture.with(leafVendor, 0, Registers{
		EAX: 0x0000000D,
		EBX: vendor.EBX,
		ECX: vendor.ECX,
		EDX: vendor.EDX,
	})
	fixture.with(leafMaxExtended, 0, Registers{
		EAX: 0x8000001E,
	})
	basic1 := withBits(Registers{}, registerECX, 0, 1, 9, 12, 19, 20, 25, 28)
	basic1 = withBits(basic1, registerEDX, 23, 25, 26)
	fixture.with(leafBasic1, 0, basic1)
	fixture.with(leafBasic7, 0, Registers{})
	extended1 := withBits(Registers{}, registerECX, 2, 6, 11, 16)
	extended1 = withBits(extended1, registerEDX, 22, 29, 30, 31)
	fixture.with(leafExtended1, 0, extended1)
	fixture.with(leafExtended7, 0, withBits(Registers{}, registerEDX, 8))
	return fixture
}

func TestInstructionSetIntel(t *testing.T) {
	fixture := intelFeatureFixture()
	got := instructionSet(8, 4, fixtureVendor(fixture), fixture.read)
	want := "HT, MMX, SSE(1, 2, 3, 3S, 4.1, 4.2), AVX(1, 2), FMA(3), AES, CLMUL, RdRand, SHA, SGX, VT-x, x86-64"
	if got != want {
		t.Fatalf("instructionSet() = %q, want %q", got, want)
	}
}

func TestInstructionSetAMD(t *testing.T) {
	fixture := amdFeatureFixture()
	got := instructionSet(16, 8, fixtureVendor(fixture), fixture.read)
	want := "SMT, MMX(+), 3DNOW!(+), SSE(1, 2, 3, 3S, 4.1, 4.2, 4A), XOP, AVX(1), FMA(3, 4), AES, CLMUL, AMD-V, x86-64"
	if got != want {
		t.Fatalf("instructionSet() = %q, want %q", got, want)
	}
}

func TestInstructionSetAllZero(t *testing.T) {
	fixture := featureFixture{}
	got := instructionSet(1, 1, VendorUnknown, fixture.read)
	if got != "" {
		t.Fatalf("instructionSet() = %q, want empty", got)
	}
}

func TestInstructionSetPrefix(t *testing.T) {
	intel := intelFeatureFixture()
	amd := amdFeatureFixture()
	withHyperThreading := instructionSet(8, 4, VendorIntel, intel.read)
	if !strings.HasPrefix(withHyperThreading, "HT, ") {
		t.Fatalf("instructionSet() = %q, want an HT prefix", withHyperThreading)
	}
	if count := strings.Count(withHyperThreading, "HT"); count != 1 {
		t.Fatalf("instructionSet() contains HT %d times, want 1", count)
	}
	withoutHyperThreading := instructionSet(4, 4, VendorIntel, intel.read)
	if strings.HasPrefix(withoutHyperThreading, "HT") {
		t.Fatalf("instructionSet() = %q, want no HT prefix", withoutHyperThreading)
	}
	if !strings.HasPrefix(withoutHyperThreading, "MMX, ") {
		t.Fatalf("instructionSet() = %q, want it to start with MMX", withoutHyperThreading)
	}
	withSMT := instructionSet(16, 8, VendorAMD, amd.read)
	if !strings.HasPrefix(withSMT, "SMT, ") {
		t.Fatalf("instructionSet() = %q, want an SMT prefix", withSMT)
	}
	if count := strings.Count(withSMT, "SMT"); count != 1 {
		t.Fatalf("instructionSet() contains SMT %d times, want 1", count)
	}
}

func TestInstructionSetStable(t *testing.T) {
	fixture := intelFeatureFixture()
	first := instructionSet(8, 4, fixtureVendor(fixture), fixture.read)
	second := instructionSet(8, 4, fixtureVendor(fixture), fixture.read)
	if first != second {
		t.Fatalf("instructionSet() is not stable: %q then %q", first, second)
	}
}
