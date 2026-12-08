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

package format

// Reference documentation:
// https://physics.nist.gov/cuu/Units/binary.html

var binaryUnits = []string{
	"B",
	"KiB",
	"MiB",
	"GiB",
	"TiB",
	"PiB",
	"EiB",
}

var siUnits = []string{
	"B",
	"kB",
	"MB",
	"GB",
	"TB",
	"PB",
	"EB",
}

func Binary(bytes uint64) (float64, string) {
	index := 0
	for index+1 < len(binaryUnits) && bytes >= 1<<(10*(index+1)) {
		index++
	}
	return float64(bytes) / float64(uint64(1)<<(10*index)), binaryUnits[index]
}

func SI(bytes uint64) (float64, string) {
	divisors := [...]uint64{
		1,
		1e3,
		1e6,
		1e9,
		1e12,
		1e15,
		1e18,
	}
	index := 0
	for index+1 < len(siUnits) && bytes >= divisors[index+1] {
		index++
	}
	return float64(bytes) / float64(divisors[index]), siUnits[index]
}
