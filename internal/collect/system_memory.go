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

package collect

import (
	"fmt"
	"math"

	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

var memoryLabels = []string{
	"Used",
	"Buffers",
	"Cached",
	"Free",
	"Swap",
}

const memoryWidthOffset = 4

func fillMemory(frame *model.Frame, memory sysinfo.Memory) {
	if memory.Total == 0 {
		for _, name := range memoryLabels {
			frame.Set(name, model.Unavailable("total memory is zero"))
		}
		return
	}

	memoryRows := newBinaryFormatter(memory.Total)
	frame.Set("Used", model.Known(memoryRows.row(memory.Used)))
	if memory.BuffersKnown {
		frame.Set("Buffers", model.Known(memoryRows.row(memory.Buffers)))
	} else {
		frame.Set("Buffers", model.Unavailable("GlobalMemoryStatusEx reports no buffers"))
	}
	if memory.CachedKnown {
		frame.Set("Cached", model.Known(memoryRows.row(memory.Cached)))
	} else {
		frame.Set("Cached", model.Unavailable("GlobalMemoryStatusEx reports no cache"))
	}
	frame.Set("Free", model.Known(memoryRows.row(memory.Free)))
	if memory.SwapKnown && memory.SwapTotal > 0 {
		swapRows := newBinaryFormatter(memory.SwapTotal)
		frame.Set("Swap", model.Known(swapRows.row(memory.SwapUsed)))
	}
}

type binaryFormatter struct {
	total   float64
	divisor float64
	unit    string
	width   int
}

func newBinaryFormatter(total uint64) binaryFormatter {
	value, unit := format.Binary(total)
	return binaryFormatter{
		total:   value,
		divisor: float64(total) / value,
		unit:    unit,
		width:   int(math.Log10(value)) + memoryWidthOffset,
	}
}

func (f binaryFormatter) row(bytes uint64) string {
	return fmt.Sprintf("%*.2f %s / %*.2f %s", f.width, float64(bytes)/f.divisor,
		f.unit, f.width, f.total, f.unit)
}
