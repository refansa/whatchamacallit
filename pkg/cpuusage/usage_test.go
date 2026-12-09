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

package cpuusage

import (
	"errors"
	"testing"
)

func fakeReader(values []Counters, readErr error) Reader {
	index := 0
	return func() (Counters, error) {
		if readErr != nil {
			return Counters{}, readErr
		}
		if index >= len(values) {
			return values[len(values)-1], nil
		}
		value := values[index]
		index++
		return value, nil
	}
}

func TestSamplerFirstSampleIsZero(t *testing.T) {
	sampler := NewSamplerWith(fakeReader([]Counters{
		{
			Busy:  200,
			Total: 1000,
		},
	}, nil))
	value, err := sampler.Sample()
	if err != nil {
		t.Fatalf("Sample returned %v", err)
	}
	if value != 0 {
		t.Errorf("first sample = %f", value)
	}
}

func TestSamplerComputesDelta(t *testing.T) {
	sampler := NewSamplerWith(fakeReader([]Counters{
		{
			Busy:  200,
			Total: 1000,
		},
		{
			Busy:  700,
			Total: 2000,
		},
	}, nil))
	if _, err := sampler.Sample(); err != nil {
		t.Fatal(err)
	}
	value, err := sampler.Sample()
	if err != nil {
		t.Fatalf("Sample returned %v", err)
	}
	if value != 50 {
		t.Errorf("usage = %f", value)
	}
}

func TestSamplerIdenticalSnapshots(t *testing.T) {
	counters := Counters{
		Busy:  200,
		Total: 1000,
	}
	sampler := NewSamplerWith(fakeReader([]Counters{
		counters,
		counters,
	}, nil))
	if _, err := sampler.Sample(); err != nil {
		t.Fatal(err)
	}
	value, err := sampler.Sample()
	if err != nil {
		t.Fatalf("Sample returned %v", err)
	}
	if value != 0 {
		t.Errorf("usage = %f", value)
	}
}

func TestSamplerCounterRegression(t *testing.T) {
	sampler := NewSamplerWith(fakeReader([]Counters{
		{
			Busy:  100,
			Total: 1000,
		},
		{
			Busy:  50,
			Total: 900,
		},
		{
			Busy:  150,
			Total: 1900,
		},
	}, nil))
	if _, err := sampler.Sample(); err != nil {
		t.Fatal(err)
	}
	value, err := sampler.Sample()
	if err != nil {
		t.Fatalf("Sample returned %v", err)
	}
	if value != 0 {
		t.Errorf("regressed sample = %f", value)
	}
	value, err = sampler.Sample()
	if err != nil {
		t.Fatalf("Sample returned %v", err)
	}
	if value != 10 {
		t.Errorf("usage after reset = %f", value)
	}
}

func TestSamplerPropagatesReadError(t *testing.T) {
	sampler := NewSamplerWith(fakeReader(nil, errors.New("read failed")))
	if _, err := sampler.Sample(); err == nil {
		t.Error("expected an error")
	}
}
