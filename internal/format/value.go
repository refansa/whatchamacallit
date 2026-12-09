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
	"math"
	"strconv"
	"strings"
)

const (
	frequencyWidth              = 4
	multiplierWidth             = 4
	multiplierPrecision         = 1
	multiplierNoBoundsPrecision = 2
	multiplierBoundThreshold    = 10.0
	multiplierBoundLowDecimals  = 1
	multiplierBoundHighDecimals = 0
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

func MHzInt(v float64) string {
	return fmt.Sprintf("%*d MHz", frequencyWidth, int(math.Round(v)))
}

func Voltage(v float64) string {
	return fmt.Sprintf("%.3f V", v)
}

func MBps(v float64) string {
	return fmt.Sprintf("%.1f MB/s", v)
}

func Multiplier(current, minimum, maximum float64) string {
	if current <= 0 {
		return ""
	}
	if minimum <= 0 && maximum <= 0 {
		return "x " + strconv.FormatFloat(current, 'f', multiplierNoBoundsPrecision, 64)
	}
	return fmt.Sprintf("x%*.*f (%s-%s)", multiplierWidth, multiplierPrecision, current, multiplierBound(minimum), multiplierBound(maximum))
}

func multiplierBound(value float64) string {
	if value <= 0 {
		return "?"
	}
	decimals := multiplierBoundHighDecimals
	if value < multiplierBoundThreshold {
		decimals = multiplierBoundLowDecimals
	}
	return strconv.FormatFloat(value, 'f', decimals, 64)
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
