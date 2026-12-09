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

package format_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/internal/format"
)

func TestCacheShort(t *testing.T) {
	cases := []struct {
		name      string
		instances int
		size      int
		unit      string
		assoc     int
		want      string
	}{
		{
			name:      "single",
			instances: 1,
			size:      32,
			unit:      "KB",
			assoc:     8,
			want:      "32 KB, 8-way",
		},
		{
			name:      "shared",
			instances: 4,
			size:      32,
			unit:      "KB",
			assoc:     8,
			want:      "4 x 32 KB, 8-way",
		},
		{
			name:      "fully associative",
			instances: 1,
			size:      512,
			unit:      "KB",
			assoc:     0,
			want:      "512 KB, fully associative",
		},
		{
			name:      "megabytes",
			instances: 1,
			size:      8,
			unit:      "MB",
			assoc:     16,
			want:      "8 MB, 16-way",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			got := format.CacheShort(testCase.instances, testCase.size, testCase.unit, testCase.assoc)
			if got != testCase.want {
				t.Errorf("CacheShort() = %q, want %q", got, testCase.want)
			}
		})
	}
}
