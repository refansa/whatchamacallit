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
	"strconv"
	"strings"
	"testing"
)

func TestNameTable(t *testing.T) {
	word := strconv.Itoa(strconv.IntSize)
	expected := []string{
		"# 0: Sequential " + word + "-bit reads",
		"# 1: Sequential 128-bit reads",
		"# 2: Sequential 256-bit reads",
		"# 3: Sequential 512-bit reads",
		"# 4: Sequential " + word + "-bit nontemporal reads",
		"# 5: Sequential 128-bit nontemporal reads",
		"# 6: Sequential 256-bit nontemporal reads",
		"# 7: Sequential 512-bit nontemporal reads",
		"# 8: Sequential " + word + "-bit writes",
		"# 9: Sequential 128-bit writes",
		"#10: Sequential 256-bit writes",
		"#11: Sequential 512-bit writes",
		"#12: Sequential " + word + "-bit nontemporal writes",
		"#13: Sequential 128-bit nontemporal writes",
		"#14: Sequential 256-bit nontemporal writes",
		"#15: Sequential 512-bit nontemporal writes",
		"#16: Random " + word + "-bit reads",
		"#17: Random 128-bit reads",
		"#18: Random 256-bit reads",
		"#19: Random 128-bit nontemporal reads",
		"#20: Random 256-bit nontemporal reads",
		"#21: Random " + word + "-bit writes",
		"#22: Random 128-bit writes",
		"#23: Random 256-bit writes",
		"#24: Random 128-bit nontemporal writes",
		"#25: Random 256-bit nontemporal writes",
		"#26: Sequential " + word + "-bit copy",
		"#27: Sequential 128-bit copy",
		"#28: Sequential 256-bit copy",
		"#29: Sequential 512-bit copy",
	}
	tests := Tests()
	if len(tests) != TestCount {
		t.Fatalf("tests = %d, want %d", len(tests), TestCount)
	}
	if len(expected) != TestCount {
		t.Fatalf("expected = %d, want %d", len(expected), TestCount)
	}
	for index, test := range tests {
		if got := test.Name(); got != expected[index] {
			t.Errorf("name %d = %q, want %q", index, got, expected[index])
		}
	}
}

func TestTableRequirements(t *testing.T) {
	expected := []Requirement{
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementAVX512,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementAVX512,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementAVX512,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementAVX512,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementSSE2,
		RequirementAVX2,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementSSE2,
		RequirementAVX2,
		RequirementNone,
		RequirementSSE2,
		RequirementAVX2,
		RequirementAVX512,
	}
	for _, test := range Tests() {
		if got := test.Requires(); got != expected[test] {
			t.Errorf("test %d requires %d, want %d", int(test), got, expected[test])
		}
	}
}

func TestAvailability(t *testing.T) {
	sse2Only := Features{
		SSE2: true,
	}
	avx2Only := Features{
		AVX2: true,
	}
	if !Test(1).Available(sse2Only) {
		t.Error("128-bit test is unavailable on SSE2")
	}
	if Test(3).Available(sse2Only) {
		t.Error("512-bit test is available on SSE2")
	}
	if Test(3).Available(avx2Only) {
		t.Error("512-bit test is available on AVX2")
	}
	if !Test(2).Available(avx2Only) {
		t.Error("256-bit test is unavailable on AVX2")
	}
	if !Test(0).Available(Features{}) {
		t.Error("register test requires an instruction set")
	}
	for _, test := range Tests() {
		available := test.Available(sse2Only)
		marked := strings.Contains(test.Label(sse2Only), unavailableSuffix)
		if available == marked {
			t.Errorf("test %d availability %t disagrees with label %q", int(test), available, test.Label(sse2Only))
		}
	}
	if got := Test(1).Label(sse2Only); got != Test(1).Name() {
		t.Errorf("available label = %q, want %q", got, Test(1).Name())
	}
	if got := Test(3).Label(sse2Only); got != Test(3).Name()+unavailableSuffix {
		t.Errorf("unavailable label = %q, want %q", got, Test(3).Name()+unavailableSuffix)
	}
}
