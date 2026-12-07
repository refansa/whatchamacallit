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

import (
	"fmt"
	"strconv"
	"strings"
)

func CPUID(v uint32, decimal bool) string {
	if decimal {
		return strconv.FormatUint(uint64(v), 10)
	}
	return "0x" + strings.ToUpper(strconv.FormatUint(uint64(v), 16))
}

func MHz(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64) + " MHz"
}

func Percent(v float64) string {
	return fmt.Sprintf("%6.2f %%", v)
}

func SpeedComposite(configured, maximum string) string {
	parts := make([]string, 0, 2)
	if configured != "" {
		parts = append(parts, configured+" (configured)")
	}
	if maximum != "" {
		parts = append(parts, maximum+" (max)")
	}
	return strings.Join(parts, " / ")
}

func VoltageComposite(minimum, configured, maximum string) string {
	parts := make([]string, 0, 3)
	if minimum != "" {
		parts = append(parts, minimum+" (min)")
	}
	if configured != "" {
		parts = append(parts, configured+" (configured)")
	}
	if maximum != "" {
		parts = append(parts, maximum+" (max)")
	}
	return strings.Join(parts, " / ")
}
