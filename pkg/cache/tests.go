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

package cache

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf

import (
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sys/cpu"
)

const TestCount = 30

const (
	registerWidth     = 0
	vector128Bytes    = 16
	vector256Bytes    = 32
	vector512Bytes    = 64
	selectedNameForm  = "#%2d: %s"
	unavailableSuffix = " (unavailable)"
)

type Requirement uint8

const (
	RequirementNone Requirement = iota
	RequirementSSE2
	RequirementAVX2
	RequirementAVX512
)

type Test uint8

type operation uint8

const (
	operationRead operation = iota
	operationWrite
	operationCopy
)

type testSpec struct {
	name      string
	requires  Requirement
	operation operation
	width     int
	random    bool
}

var testSpecs = [TestCount]testSpec{
	{
		name:      "Sequential %d-bit reads",
		requires:  RequirementNone,
		operation: operationRead,
		width:     registerWidth,
		random:    false,
	},
	{
		name:      "Sequential 128-bit reads",
		requires:  RequirementSSE2,
		operation: operationRead,
		width:     vector128Bytes,
		random:    false,
	},
	{
		name:      "Sequential 256-bit reads",
		requires:  RequirementAVX2,
		operation: operationRead,
		width:     vector256Bytes,
		random:    false,
	},
	{
		name:      "Sequential 512-bit reads",
		requires:  RequirementAVX512,
		operation: operationRead,
		width:     vector512Bytes,
		random:    false,
	},
	{
		name:      "Sequential %d-bit nontemporal reads",
		requires:  RequirementNone,
		operation: operationRead,
		width:     registerWidth,
		random:    false,
	},
	{
		name:      "Sequential 128-bit nontemporal reads",
		requires:  RequirementSSE2,
		operation: operationRead,
		width:     vector128Bytes,
		random:    false,
	},
	{
		name:      "Sequential 256-bit nontemporal reads",
		requires:  RequirementAVX2,
		operation: operationRead,
		width:     vector256Bytes,
		random:    false,
	},
	{
		name:      "Sequential 512-bit nontemporal reads",
		requires:  RequirementAVX512,
		operation: operationRead,
		width:     vector512Bytes,
		random:    false,
	},
	{
		name:      "Sequential %d-bit writes",
		requires:  RequirementNone,
		operation: operationWrite,
		width:     registerWidth,
		random:    false,
	},
	{
		name:      "Sequential 128-bit writes",
		requires:  RequirementSSE2,
		operation: operationWrite,
		width:     vector128Bytes,
		random:    false,
	},
	{
		name:      "Sequential 256-bit writes",
		requires:  RequirementAVX2,
		operation: operationWrite,
		width:     vector256Bytes,
		random:    false,
	},
	{
		name:      "Sequential 512-bit writes",
		requires:  RequirementAVX512,
		operation: operationWrite,
		width:     vector512Bytes,
		random:    false,
	},
	{
		name:      "Sequential %d-bit nontemporal writes",
		requires:  RequirementNone,
		operation: operationWrite,
		width:     registerWidth,
		random:    false,
	},
	{
		name:      "Sequential 128-bit nontemporal writes",
		requires:  RequirementSSE2,
		operation: operationWrite,
		width:     vector128Bytes,
		random:    false,
	},
	{
		name:      "Sequential 256-bit nontemporal writes",
		requires:  RequirementAVX2,
		operation: operationWrite,
		width:     vector256Bytes,
		random:    false,
	},
	{
		name:      "Sequential 512-bit nontemporal writes",
		requires:  RequirementAVX512,
		operation: operationWrite,
		width:     vector512Bytes,
		random:    false,
	},
	{
		name:      "Random %d-bit reads",
		requires:  RequirementNone,
		operation: operationRead,
		width:     registerWidth,
		random:    true,
	},
	{
		name:      "Random 128-bit reads",
		requires:  RequirementSSE2,
		operation: operationRead,
		width:     vector128Bytes,
		random:    true,
	},
	{
		name:      "Random 256-bit reads",
		requires:  RequirementAVX2,
		operation: operationRead,
		width:     vector256Bytes,
		random:    true,
	},
	{
		name:      "Random 128-bit nontemporal reads",
		requires:  RequirementSSE2,
		operation: operationRead,
		width:     vector128Bytes,
		random:    true,
	},
	{
		name:      "Random 256-bit nontemporal reads",
		requires:  RequirementAVX2,
		operation: operationRead,
		width:     vector256Bytes,
		random:    true,
	},
	{
		name:      "Random %d-bit writes",
		requires:  RequirementNone,
		operation: operationWrite,
		width:     registerWidth,
		random:    true,
	},
	{
		name:      "Random 128-bit writes",
		requires:  RequirementSSE2,
		operation: operationWrite,
		width:     vector128Bytes,
		random:    true,
	},
	{
		name:      "Random 256-bit writes",
		requires:  RequirementAVX2,
		operation: operationWrite,
		width:     vector256Bytes,
		random:    true,
	},
	{
		name:      "Random 128-bit nontemporal writes",
		requires:  RequirementSSE2,
		operation: operationWrite,
		width:     vector128Bytes,
		random:    true,
	},
	{
		name:      "Random 256-bit nontemporal writes",
		requires:  RequirementAVX2,
		operation: operationWrite,
		width:     vector256Bytes,
		random:    true,
	},
	{
		name:      "Sequential %d-bit copy",
		requires:  RequirementNone,
		operation: operationCopy,
		width:     registerWidth,
		random:    false,
	},
	{
		name:      "Sequential 128-bit copy",
		requires:  RequirementSSE2,
		operation: operationCopy,
		width:     vector128Bytes,
		random:    false,
	},
	{
		name:      "Sequential 256-bit copy",
		requires:  RequirementAVX2,
		operation: operationCopy,
		width:     vector256Bytes,
		random:    false,
	},
	{
		name:      "Sequential 512-bit copy",
		requires:  RequirementAVX512,
		operation: operationCopy,
		width:     vector512Bytes,
		random:    false,
	},
}

type Features struct {
	SSE2   bool
	AVX2   bool
	AVX512 bool
}

func CurrentFeatures() Features {
	return Features{
		SSE2:   cpu.X86.HasSSE2,
		AVX2:   cpu.X86.HasAVX2,
		AVX512: cpu.X86.HasAVX512F,
	}
}

func Tests() []Test {
	tests := make([]Test, TestCount)
	for index := range tests {
		tests[index] = Test(index)
	}
	return tests
}

func (t Test) Name() string {
	spec, ok := testSpecFor(t)
	if !ok {
		return fmt.Sprintf("#%2d: unknown test", int(t))
	}
	name := strings.Replace(spec.name, "%d", strconv.Itoa(strconv.IntSize), 1)
	return fmt.Sprintf(selectedNameForm, int(t), name)
}

func (t Test) Requires() Requirement {
	spec, ok := testSpecFor(t)
	if !ok {
		return RequirementNone
	}
	return spec.requires
}

func (t Test) Available(features Features) bool {
	spec, ok := testSpecFor(t)
	if !ok {
		return false
	}
	return features.supports(spec.requires)
}

func (t Test) Label(features Features) string {
	label := t.Name()
	if !t.Available(features) {
		label += unavailableSuffix
	}
	return label
}

func (f Features) supports(instruction Requirement) bool {
	switch instruction {
	case RequirementNone:
		return true
	case RequirementSSE2:
		return f.SSE2
	case RequirementAVX2:
		return f.AVX2
	case RequirementAVX512:
		return f.AVX512
	default:
		return false
	}
}

func testSpecFor(t Test) (testSpec, bool) {
	if int(t) >= len(testSpecs) {
		return testSpec{}, false
	}
	return testSpecs[t], true
}
