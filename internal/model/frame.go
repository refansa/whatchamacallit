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

import (
	"fmt"

	"github.com/refansa/whatchamacallit/internal/format"
)

type FrameKind string

const (
	KindCPUType FrameKind = "cpu-type"
	KindDIMM    FrameKind = "dimm"
	KindCard    FrameKind = "card"
	KindCore    FrameKind = "core"
)

type Frame struct {
	Name   string
	Index  int
	Kind   FrameKind
	Labels []Label
}

func CPUTypeFrame(index int, purpose string, labels []Label) Frame {
	return Frame{
		Name:   format.CPUTypeName(index, purpose),
		Index:  index,
		Kind:   KindCPUType,
		Labels: labels,
	}
}

func DIMMFrame(index int, labels []Label) Frame {
	return Frame{
		Name:   fmt.Sprintf("Stick %d", index),
		Index:  index,
		Kind:   KindDIMM,
		Labels: labels,
	}
}

func CardFrame(index int, labels []Label) Frame {
	return Frame{
		Name:   fmt.Sprintf("Card %d", index),
		Index:  index,
		Kind:   KindCard,
		Labels: labels,
	}
}

func (f *Frame) Set(name string, v Value) {
	for i := range f.Labels {
		if f.Labels[i].Name == name {
			f.Labels[i].Value = v
			return
		}
	}
	f.Labels = append(f.Labels, Label{
		Name:  name,
		Value: v,
	})
}
