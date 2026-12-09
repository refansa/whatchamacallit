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
// https://github.com/anrieff/libcpuid/blob/master/libcpuid/recog_intel.c

const (
	leafStructuredExtendedFeatures = 7
	leafHybridInformation          = 0x1a
	leafDeterministicCache         = 4
	hybridFeatureBit               = 15
	hybridCoreTypeShift            = 24
	hybridCoreTypeAtom             = 0x20
	hybridCoreTypeCore             = 0x40
	deterministicCacheSubleaf      = 3
)

type CoreKind uint8

const (
	CoreKindGeneral CoreKind = iota
	CoreKindPerformance
	CoreKindEfficiency
	CoreKindLowPowerEfficiency
)

func HybridCoreKind() CoreKind {
	if CurrentArchitecture() != ArchitectureX86 {
		return CoreKindGeneral
	}
	extended, ok := Leaf(leafStructuredExtendedFeatures, 0)
	if !ok || extended.EDX&(uint32(1)<<hybridFeatureBit) == 0 {
		return CoreKindGeneral
	}
	hybrid, ok := Leaf(leafHybridInformation, 0)
	if !ok {
		return CoreKindGeneral
	}
	switch hybrid.EAX >> hybridCoreTypeShift {
	case hybridCoreTypeAtom:
		cache, ok := Leaf(leafDeterministicCache, deterministicCacheSubleaf)
		if ok && cache.EAX != 0 {
			return CoreKindEfficiency
		}
		return CoreKindLowPowerEfficiency
	case hybridCoreTypeCore:
		return CoreKindPerformance
	default:
		return CoreKindGeneral
	}
}
