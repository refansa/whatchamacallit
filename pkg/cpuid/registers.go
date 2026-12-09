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

type Registers struct {
	EAX uint32
	EBX uint32
	ECX uint32
	EDX uint32
}

func readLeaf(leaf, subleaf uint32) Registers {
	eax, ebx, ecx, edx := cpuid(leaf, subleaf)
	return Registers{
		EAX: eax,
		EBX: ebx,
		ECX: ecx,
		EDX: edx,
	}
}

func Leaf(leaf, subleaf uint32) (Registers, bool) {
	if CurrentArchitecture() != ArchitectureX86 {
		return Registers{}, false
	}
	return readLeaf(leaf, subleaf), true
}

func Leaf1() (uint32, bool) {
	if CurrentArchitecture() != ArchitectureX86 {
		return 0, false
	}
	return readLeaf(1, 0).EAX, true
}
