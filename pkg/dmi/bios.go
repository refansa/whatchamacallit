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

type BIOS struct {
	Vendor       string
	Version      string
	Date         string
	ROMSize      byte
	ROMSizeKnown bool
}

func (t *Table) BIOS() (BIOS, bool) {
	structure, ok := t.first(0)
	if !ok {
		return BIOS{}, false
	}
	return BIOS{
		Vendor:       trimString(structure.String(structure.field(0x04))),
		Version:      trimString(structure.String(structure.field(0x05))),
		Date:         trimString(structure.String(structure.field(0x08))),
		ROMSize:      structure.field(0x09),
		ROMSizeKnown: true,
	}, true
}
