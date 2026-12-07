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

import "strconv"

type TemperatureUnit uint8

const (
	Celsius TemperatureUnit = iota
	Fahrenheit
	Kelvin
	Rankine
)

func Temperature(celsius float64, unit TemperatureUnit) string {
	var value float64
	var suffix string

	switch unit {
	case Fahrenheit:
		value = celsius*9/5 + 32
		suffix = "°F"
	case Kelvin:
		value = celsius + 273.15
		suffix = "K"
	case Rankine:
		value = celsius*9/5 + 491.67
		suffix = "Ra"
	default:
		value = celsius
		suffix = "°C"
	}

	return strconv.FormatFloat(value, 'f', 2, 64) + suffix
}
