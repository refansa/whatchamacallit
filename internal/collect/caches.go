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

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf

import (
	"context"
	"strconv"

	"github.com/refansa/whatchamacallit/internal/format"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/cache"
)

const (
	l1Depth              = 1
	l2Depth              = 2
	l3Depth              = 3
	l4Depth              = 4
	maximumCacheTabDepth = l4Depth
	bytesPerMegabyte     = 1024
)

type Caches struct {
	Read  func() ([]cache.Level, error)
	Bench func([]cache.Level, cache.Test) ([]float64, error)
	Test  cache.Test
}

func NewCaches() Caches {
	return Caches{
		Read:  cache.Read,
		Bench: cache.Measure,
	}
}

func (c Caches) Name() string {
	return "caches"
}

func (c Caches) Fill(ctx context.Context, d *model.Data) error {
	levels, err := c.Read()
	if err != nil {
		return err
	}
	tab := d.Tab("Caches")
	for _, level := range levels {
		if level.Depth > maximumCacheTabDepth {
			continue
		}
		frame := tab.Frame(cacheFrameName(level))
		frame.Set("Size", model.Known(cacheSize(level)))
		frame.Set("Associativity", model.Known(cacheAssociativity(level.Assoc)))
		frame.Set("Line Size", model.Known(strconv.Itoa(level.LineSize)+" B"))
		frame.Set("Speed", model.Unknown("measuring"))
	}
	frame := tab.Frame("Test")
	frame.Set("Selected", model.Known(c.Test.Label(cache.CurrentFeatures())))
	return nil
}

func (c Caches) Measure(d *model.Data) {
	levels, err := c.Read()
	if err != nil {
		return
	}
	speeds, err := c.Bench(levels, c.Test)
	if err != nil {
		return
	}
	tab := d.Tab("Caches")
	index := 0
	for levelIndex, level := range levels {
		if level.Depth > maximumCacheTabDepth {
			continue
		}
		if index >= len(tab.Frames) || levelIndex >= len(speeds) {
			break
		}
		tab.Frames[index].Set("Speed", model.Known(format.MBps(speeds[levelIndex])))
		index++
	}
}

func cacheFrameName(level cache.Level) string {
	switch level.Depth {
	case l1Depth:
		if level.Kind == cache.Instruction {
			return "L1 Instruction"
		}
		return "L1 Data"
	case l2Depth:
		return "L2"
	case l3Depth:
		return "L3"
	default:
		return "L4"
	}
}

func cacheSize(level cache.Level) string {
	size := strconv.Itoa(level.SizeKB) + " KB"
	if level.Depth >= l3Depth {
		size = strconv.FormatFloat(float64(level.SizeKB)/bytesPerMegabyte, 'f', -1, 64) + " MB"
	}
	if level.Instances > 1 {
		return strconv.Itoa(level.Instances) + " x " + size
	}
	return size
}

func cacheAssociativity(associativity int) string {
	if associativity < 1 {
		return "fully associative"
	}
	return strconv.Itoa(associativity) + "-way"
}
