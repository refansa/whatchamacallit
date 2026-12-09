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

const percentScale = 100.0

type Counters struct {
	Busy  uint64
	Total uint64
}

type Reader func() (Counters, error)

type Sampler struct {
	read     Reader
	previous Counters
	started  bool
}

func NewSampler() *Sampler {
	return NewSamplerWith(readCounters)
}

func NewSamplerWith(read Reader) *Sampler {
	return &Sampler{
		read: read,
	}
}

func (s *Sampler) Sample() (float64, error) {
	current, err := s.read()
	if err != nil {
		return 0, err
	}
	if !s.started {
		s.previous = current
		s.started = true
		return 0, nil
	}
	previous := s.previous
	s.previous = current
	if current.Busy < previous.Busy || current.Total < previous.Total {
		return 0, nil
	}
	busy := current.Busy - previous.Busy
	total := current.Total - previous.Total
	if total == 0 {
		return 0, nil
	}
	return float64(busy) / float64(total) * percentScale, nil
}
