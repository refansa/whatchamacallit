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

package efi

import (
	"bufio"
	"errors"
	"io"
	"strings"
)

var (
	ErrToolUnavailable = errors.New("efi-readvar is not installed")
	ErrUnsupported     = errors.New("no user-mode access to EFI variables")
)

const (
	subjectHeader = "Subject:"
	issuerHeader  = "Issuer:"
)

type Key struct {
	Subject string
	Issuer  string
}

func (k Key) Empty() bool {
	return k.Subject == "" && k.Issuer == ""
}

func Parse(r io.Reader) (Key, error) {
	lines := make([]string, 0, 32)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return Key{}, err
	}
	var key Key
	for index, line := range lines {
		switch strings.TrimSpace(line) {
		case subjectHeader:
			key.Subject = parseBlock(lines, index)
		case issuerHeader:
			key.Issuer = parseBlock(lines, index)
		}
	}
	return key, nil
}

func parseBlock(lines []string, header int) string {
	indent := indentWidth(lines[header])
	parts := make([]string, 0, 1)
	for index := header + 1; index < len(lines); index++ {
		line := lines[index]
		if strings.TrimSpace(line) == "" {
			break
		}
		if indentWidth(line) <= indent {
			break
		}
		parts = append(parts, strings.TrimSpace(line))
	}
	return displayName(strings.Join(parts, " "))
}

func indentWidth(line string) int {
	return len(line) - len(strings.TrimLeft(line, " \t"))
}

func displayName(value string) string {
	if _, rest, ok := strings.Cut(value, "="); ok {
		value = rest
	}
	return strings.TrimSpace(value)
}
