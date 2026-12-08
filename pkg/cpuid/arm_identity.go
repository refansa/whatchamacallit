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

package cpuid

// Reference documentation:
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/arch/x86/cpuinfo.rst

import (
	"strconv"
	"strings"
)

type ArmIdentity struct {
	Implementer uint32
	Variant     uint32
	Part        uint32
	Revision    uint32
	Present     bool
}

func ParseArmCPUInfo(data string) (ArmIdentity, bool) {
	values := make(map[string]uint32)
	for _, line := range strings.Split(data, "\n") {
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		field := strings.TrimSpace(key)
		switch field {
		case "CPU implementer", "CPU variant", "CPU part", "CPU revision":
			parsed, err := strconv.ParseUint(strings.TrimSpace(value), 0, 32)
			if err == nil {
				values[field] = uint32(parsed)
			}
		}
	}
	if len(values) != 4 {
		return ArmIdentity{}, false
	}
	return ArmIdentity{
		Implementer: values["CPU implementer"],
		Variant:     values["CPU variant"],
		Part:        values["CPU part"],
		Revision:    values["CPU revision"],
		Present:     true,
	}, true
}
