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
	"testing"

	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

const registerKeyShift = 32

type fakeLeaves map[uint64]cpuid.Registers

func leafKey(leaf, subleaf uint32) uint64 {
	return uint64(leaf)<<registerKeyShift | uint64(subleaf)
}

func (f fakeLeaves) Leaf(leaf, subleaf uint32) cpuid.Registers {
	return f[leafKey(leaf, subleaf)]
}

func deterministicRecord(cacheType, depth, ways, sets, line, sharing uint32) cpuid.Registers {
	eax := cacheType | depth<<deterministicLevelShift | (sharing-1)<<deterministicSharingShift
	ebx := (line - 1) | (ways-1)<<deterministicWaysShift
	return cpuid.Registers{
		EAX: eax,
		EBX: ebx,
		ECX: sets - 1,
	}
}

func assertLevel(t *testing.T, got Level, want Level) {
	t.Helper()
	if got != want {
		t.Errorf("level = %+v, want %+v", got, want)
	}
}
