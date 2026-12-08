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

package sysinfo

import (
	"strings"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name: "double-quoted PRETTY_NAME",
			content: `NAME="Ubuntu"
VERSION="22.04.3 LTS (Jammy Jellyfish)"
PRETTY_NAME="Ubuntu 22.04.3 LTS"
ID=ubuntu`,
			want: "Ubuntu 22.04.3 LTS",
		},
		{
			name: "single-quoted PRETTY_NAME",
			content: `NAME='Fedora Linux'
PRETTY_NAME='Fedora Linux 39'`,
			want: "Fedora Linux 39",
		},
		{
			name: "unquoted PRETTY_NAME",
			content: `NAME=Alpine
PRETTY_NAME=Alpine Linux`,
			want: "Alpine Linux",
		},
		{
			name:    "missing PRETTY_NAME falls back to Linux",
			content: `NAME="Arch Linux"\nID=arch`,
			want:    "Linux",
		},
		{
			name:    "empty file falls back to Linux",
			content: ``,
			want:    "Linux",
		},
		{
			name: "malformed lines are skipped",
			content: `this is not a key value pair
PRETTY_NAME="Debian GNU/Linux 12"
=no-key`,
			want: "Debian GNU/Linux 12",
		},
		{
			name:    "value with equals sign is preserved",
			content: `PRETTY_NAME="A=B Distro"`,
			want:    "A=B Distro",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseOSRelease(strings.NewReader(tt.content))
			if got != tt.want {
				t.Errorf("parseOSRelease() = %q, want %q", got, tt.want)
			}
		})
	}
}
