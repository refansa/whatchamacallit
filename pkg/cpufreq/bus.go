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

package cpufreq

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.dmtf.org/sites/default/files/standards/documents/DSP0134_3.8.0.pdf
// https://github.com/anrieff/libcpuid/blob/master/libcpuid/rdmsr.c

import (
	"errors"

	"github.com/refansa/whatchamacallit/pkg/dmi"
)

const (
	msrPlatformInfo = 0xCE
	msrRatioShift   = 8
	msrRatioMask    = 0xFF
)

var errNoBusClock = errors.New("no bus clock source")

type Bus struct {
	Override float64
	DMI      func() (float64, error)
	MSR      func() (uint64, error)
	BaseMHz  func() (float64, error)
}

func (b Bus) Value() (float64, error) {
	if b.Override > 0 {
		return b.Override, nil
	}
	if b.DMI != nil {
		if value, err := b.DMI(); err == nil && value > 0 {
			return value, nil
		}
	}
	if b.MSR != nil && b.BaseMHz != nil {
		raw, err := b.MSR()
		if err == nil {
			ratio := float64((raw >> msrRatioShift) & msrRatioMask)
			if ratio > 0 {
				base, baseErr := b.BaseMHz()
				if baseErr == nil && base > 0 {
					return base / ratio, nil
				}
			}
		}
	}
	return 0, errNoBusClock
}

func dmiExternalClock() (float64, error) {
	table, err := dmi.Read()
	if err != nil {
		return 0, err
	}
	processor, ok := table.Processor()
	if !ok || processor.ExternalClock == 0 {
		return 0, errNoBusClock
	}
	return float64(processor.ExternalClock), nil
}
