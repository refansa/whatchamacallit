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

package tui

import "testing"

func TestMasterKeyMap(t *testing.T) {
	keys := masterKeyMap()
	checks := []struct {
		name  string
		keys  []string
		first string
	}{
		{
			name:  "left",
			keys:  keys.Left.Keys(),
			first: "left",
		},
		{
			name:  "right",
			keys:  keys.Right.Keys(),
			first: "right",
		},
		{
			name:  "detail",
			keys:  keys.Detail.Keys(),
			first: "enter",
		},
		{
			name:  "bench",
			keys:  keys.Bench.Keys(),
			first: "b",
		},
		{
			name:  "close",
			keys:  keys.Close.Keys(),
			first: "esc",
		},
		{
			name:  "help",
			keys:  keys.Help.Keys(),
			first: "?",
		},
	}
	for _, check := range checks {
		if len(check.keys) == 0 || check.keys[0] != check.first {
			t.Fatalf("%s keys = %v", check.name, check.keys)
		}
	}
	if len(keys.Quit.Keys()) == 0 || keys.Quit.Keys()[0] != "q" {
		t.Fatalf("quit keys = %v", keys.Quit.Keys())
	}
	if len(keys.PageUp.Keys()) == 0 || keys.PageUp.Keys()[0] != "pgup" {
		t.Fatalf("page up keys = %v", keys.PageUp.Keys())
	}
	if len(keys.PageDown.Keys()) == 0 || keys.PageDown.Keys()[0] != "pgdown" {
		t.Fatalf("page down keys = %v", keys.PageDown.Keys())
	}
}
