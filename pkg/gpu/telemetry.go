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

type Sample struct {
	Value float64
	Known bool
}

type Telemetry struct {
	Temperature Sample
	Usage       Sample
	CoreVoltage Sample
	Power       Sample
	CoreClock   Sample
	MemoryClock Sample
}

type ComputeUnit struct {
	Count int
	Label string
}

type VersionSource uint8

const (
	VersionVulkan VersionSource = iota + 1
	VersionOpenCL
	VersionOpenGL
	VersionRegistry
)

type DriverVersion struct {
	Version string
	Source  VersionSource
}

type ResizableBar struct {
	BarBytes  uint64
	VRAMBytes uint64
	Enabled   bool
	Known     bool
}
