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

package cpufreq

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://github.com/anrieff/libcpuid/blob/master/libcpuid/rdmsr.c
// https://www.kernel.org/doc/html/latest/admin-guide/pm/cpufreq.html

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/refansa/whatchamacallit/internal/privilege"
	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

const (
	baseFrequencyPath = "/sys/devices/system/cpu/cpu0/cpufreq/base_frequency"
	brandClockPattern = `@\s*([0-9.]+)\s*GHz`
	msrCPU            = 0
)

var brandClock = regexp.MustCompile(brandClockPattern)

func NewBus(override float64, useDMI, useMSR bool) func() (float64, error) {
	bus := Bus{
		Override: override,
	}
	if useDMI {
		bus.DMI = dmiExternalClock
	}
	if useMSR {
		client := privilege.NewClient()
		var once sync.Once
		var raw uint64
		var readErr error
		bus.MSR = func() (uint64, error) {
			once.Do(func() {
				raw, readErr = client.ReadMSR(msrCPU, msrPlatformInfo)
			})
			return raw, readErr
		}
		bus.BaseMHz = baseMHz
	}
	return bus.Value
}

func baseMHz() (float64, error) {
	data, err := os.ReadFile(baseFrequencyPath)
	if err == nil {
		khz, parseErr := strconv.ParseFloat(strings.TrimSpace(string(data)), 64)
		if parseErr == nil && khz > 0 {
			return khz / kilohertzPerMegahertz, nil
		}
	}
	brand, _ := cpuid.Brand()
	match := brandClock.FindStringSubmatch(brand)
	if len(match) != 2 {
		return 0, errNoBusClock
	}
	ghz, parseErr := strconv.ParseFloat(match[1], 64)
	if parseErr != nil || ghz <= 0 {
		return 0, errNoBusClock
	}
	return ghz * kilohertzPerMegahertz, nil
}
