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

//go:build linux

package diagnostics

import (
	"fmt"

	"github.com/refansa/whatchamacallit/pkg/hwmon"
)

const hwmonRoot = "/sys/class/hwmon"

func hwmonProbe() Probe {
	devices, err := hwmon.Discover(hwmonRoot)
	if err != nil {
		return Probe{
			Name:   probeHwmon,
			Detail: err.Error(),
		}
	}
	if len(devices) == 0 {
		return Probe{
			Name:   probeHwmon,
			Detail: "no hwmon device",
		}
	}
	return Probe{
		Name:   probeHwmon,
		Found:  true,
		Detail: fmt.Sprintf("%d devices", len(devices)),
	}
}
