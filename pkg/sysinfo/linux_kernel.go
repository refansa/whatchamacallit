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

//go:build linux

package sysinfo

// Reference documentation:
// https://man7.org/linux/man-pages/man2/uname.2.html

import "syscall"

func GetKernel() string {
	var name syscall.Utsname
	if err := syscall.Uname(&name); err != nil {
		return "Unknown"
	}
	return formatKernel(chars(name.Sysname[:]), chars(name.Release[:]))
}

func formatKernel(sysname, release string) string {
	return sysname + " " + release
}

func chars(data []int8) string {
	out := make([]byte, 0, len(data))
	for _, value := range data {
		if value == 0 {
			break
		}
		out = append(out, byte(value))
	}
	return string(out)
}
