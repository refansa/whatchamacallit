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

import (
	"errors"
	"testing"
)

func TestBusPrecedence(t *testing.T) {
	bus := Bus{
		Override: 100,
		DMI: func() (float64, error) {
			return 99.8, nil
		},
		MSR: func() (uint64, error) {
			return 19 << msrRatioShift, nil
		},
		BaseMHz: func() (float64, error) {
			return 1900, nil
		},
	}
	value, err := bus.Value()
	if err != nil {
		t.Fatalf("Value returned %v", err)
	}
	if value != 100 {
		t.Errorf("override value = %f", value)
	}
}

func TestBusPrefersDMIOverMSR(t *testing.T) {
	bus := Bus{
		DMI: func() (float64, error) {
			return 99.8, nil
		},
		MSR: func() (uint64, error) {
			return 19 << msrRatioShift, nil
		},
		BaseMHz: func() (float64, error) {
			return 1900, nil
		},
	}
	value, err := bus.Value()
	if err != nil {
		t.Fatalf("Value returned %v", err)
	}
	if value != 99.8 {
		t.Errorf("DMI value = %f", value)
	}
}

func TestBusUsesMSRWhenDMIMissing(t *testing.T) {
	bus := Bus{
		DMI: func() (float64, error) {
			return 0, errNoBusClock
		},
		MSR: func() (uint64, error) {
			return 19 << msrRatioShift, nil
		},
		BaseMHz: func() (float64, error) {
			return 1900, nil
		},
	}
	value, err := bus.Value()
	if err != nil {
		t.Fatalf("Value returned %v", err)
	}
	if value != 100 {
		t.Errorf("MSR value = %f", value)
	}
}

func TestBusNoSource(t *testing.T) {
	bus := Bus{
		DMI: func() (float64, error) {
			return 0, errors.New("missing")
		},
	}
	if _, err := bus.Value(); err == nil {
		t.Error("expected an error")
	}
}
