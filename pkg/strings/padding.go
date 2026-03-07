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

package strings

import (
	"strings"
)

// LeftPad adds padding to the left of the provided string by the given length.
func LeftPad(s string, length int, char ...string) string {
	if length < 0 {
		panic("length did not accept negative number.")
	}

	diff := max(length-len(s), 0)

	c := " "
	if len(char) > 0 {
		c = char[0]
	}

	pad := strings.Repeat(c, diff)
	b := strings.Builder{}
	b.Grow(len(pad) + len(s))
	b.WriteString(pad)
	b.WriteString(s)

	return b.String()
}

// RightPad adds padding to the right of the provided string by the given length.
func RightPad(s string, length int, char ...string) string {
	if length < 0 {
		panic("length did not accept negative number.")
	}

	diff := max(length-len(s), 0)

	c := " "
	if len(char) > 0 {
		c = char[0]
	}

	pad := strings.Repeat(c, diff)
	b := strings.Builder{}
	b.Grow(len(s) + len(pad))
	b.WriteString(s)
	b.WriteString(pad)

	return b.String()
}
