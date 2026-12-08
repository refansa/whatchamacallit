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

import "testing"

func TestFamily(t *testing.T) {
	if got := BaseFamily(0x000006A9); got != 0x6 {
		t.Errorf("base family = %#x", got)
	}
	if got := DisplayFamily(0xF, 8); got != 0x17 {
		t.Errorf("display family = %#x", got)
	}
	if got := DisplayFamily(0x6, 8); got != 0x6 {
		t.Errorf("display family ignored extended = %#x", got)
	}
}

func TestModel(t *testing.T) {
	if got := DisplayModel(0x5, 3); got != 0x35 {
		t.Errorf("display model = %#x", got)
	}
	if got := DisplayModel(0x5, 0); got != 0x5 {
		t.Errorf("display model with no extended = %#x", got)
	}
	if got := Stepping(0x000006AF); got != 0xF {
		t.Errorf("stepping = %d", got)
	}
}

func TestCleanBrand(t *testing.T) {
	raw := "  Intel(R) Core(TM)  i7-8550U CPU \x00\x00 "
	if got := CleanBrand(raw); got != "Intel(R) Core(TM) i7-8550U CPU" {
		t.Errorf("cleaned brand = %q", got)
	}
}

func TestParseArmCPUInfo(t *testing.T) {
	fixture := "processor\t: 0\nCPU implementer\t: 0x41\nCPU architecture: 8\nCPU variant\t: 0x1\nCPU part\t: 0xd0b\nCPU revision\t: 2\n"
	identity, ok := ParseArmCPUInfo(fixture)
	if !ok {
		t.Fatal("identity not parsed")
	}
	if identity.Implementer != 0x41 || identity.Variant != 0x1 || identity.Part != 0xD0B || identity.Revision != 2 {
		t.Errorf("identity = %+v", identity)
	}
}
