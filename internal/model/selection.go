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

package model

import "fmt"

const AllFrames = -1

type Selection struct {
	Type  int
	Core  int
	Stick int
	GPU   int
}

func ClampSelection(d *Data, s Selection) (Selection, []string) {
	var warnings []string
	s.Type, warnings = clampSelection(warnings, d, KindCPUType, s.Type, "type", "CPU type", "for this CPU")
	s.Core, warnings = clampSelection(warnings, d, KindCore, s.Core, "core", "CPU core", "for this type of core")
	s.Stick, warnings = clampSelection(warnings, d, KindDIMM, s.Stick, "stick", "RAM stick", "for this system")
	s.GPU, warnings = clampSelection(warnings, d, KindCard, s.GPU, "gpu", "graphic card", "for this system")
	return s, warnings
}

func clampSelection(warnings []string, d *Data, kind FrameKind, index int, flag, noun, scope string) (int, []string) {
	if index == AllFrames {
		return index, warnings
	}
	present, maximum := frameIndices(d, kind)
	if kind == KindCore && len(present) == 0 {
		return index, warnings
	}
	if present[index] {
		return index, warnings
	}
	message := fmt.Sprintf("--%s: Selected %s (%d) is not a valid number (%d is the maximum %s)",
		flag, noun, index, maximum, scope)
	return AllFrames, append(warnings, message)
}

func frameIndices(d *Data, kind FrameKind) (map[int]bool, int) {
	present := make(map[int]bool)
	maximum := -1
	for _, tab := range d.Tabs {
		for _, frame := range tab.Frames {
			if frame.Kind != kind {
				continue
			}
			present[frame.Index] = true
			if frame.Index > maximum {
				maximum = frame.Index
			}
		}
	}
	return present, maximum
}
