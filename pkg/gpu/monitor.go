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

package gpu

import (
	"context"
	"time"
)

const debugDRIRoot = "/sys/kernel/debug/dri"

type Monitorer struct {
	Run       func(context.Context, string, ...string) ([]byte, error)
	DebugRoot string
	Timeout   time.Duration
}

func DefaultMonitorer() Monitorer {
	return Monitorer{
		Run:       runProbe,
		DebugRoot: debugDRIRoot,
		Timeout:   probeTimeout,
	}
}

func ReadTelemetry(adapters []Adapter) {
	DefaultMonitorer().Read(adapters)
}

func (m Monitorer) query(parent context.Context, name string, args ...string) []byte {
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = probeTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	run := m.Run
	if run == nil {
		run = runProbe
	}
	output, err := run(ctx, name, args...)
	if err != nil {
		return nil
	}
	return output
}

func (m Monitorer) debugRoot() string {
	if m.DebugRoot == "" {
		return debugDRIRoot
	}
	return m.DebugRoot
}
