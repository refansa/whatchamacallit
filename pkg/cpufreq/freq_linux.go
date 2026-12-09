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
// https://www.kernel.org/doc/html/latest/admin-guide/pm/cpufreq.html
// https://www.kernel.org/doc/html/latest/arch/x86/cpuinfo.html
// https://www.raspberrypi.com/documentation/computers/os.html

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	sysfsCPUPath          = "/sys/devices/system/cpu"
	kilohertzPerMegahertz = 1000
	hertzPerMegahertz     = 1000000
	vcgencmdSeparator     = "="
	vcgencmdDetail        = "vcgencmd"
	scalingFrequency      = "scaling_cur_freq"
	minimumFrequency      = "cpuinfo_min_freq"
	maximumFrequency      = "cpuinfo_max_freq"
)

type Reader struct {
	Root     string
	Vcgencmd func() (string, error)
}

func Default() Reader {
	return Reader{
		Root:     sysfsCPUPath,
		Vcgencmd: runVcgencmd,
	}
}

func Current(core int) (float64, string, error) {
	return Default().Current(core)
}

func MinMax(core int) (float64, float64, error) {
	return Default().MinMax(core)
}

func (r Reader) Current(core int) (float64, string, error) {
	data, err := os.ReadFile(r.frequencyPath(core, scalingFrequency))
	if err == nil {
		value, parseErr := parseKilohertz(string(data))
		if parseErr != nil {
			return 0, "", parseErr
		}
		return value, "", nil
	}
	if r.Vcgencmd == nil {
		return 0, "", err
	}
	output, commandErr := r.Vcgencmd()
	if commandErr != nil {
		return 0, "", err
	}
	value, parseErr := parseVcgencmd(output)
	return value, vcgencmdDetail, parseErr
}

func (r Reader) MinMax(core int) (float64, float64, error) {
	minimum, err := readKilohertz(r.frequencyPath(core, minimumFrequency))
	if err != nil {
		return 0, 0, err
	}
	maximum, err := readKilohertz(r.frequencyPath(core, maximumFrequency))
	if err != nil {
		return 0, 0, err
	}
	return minimum, maximum, nil
}

func (r Reader) frequencyPath(core int, name string) string {
	return filepath.Join(r.Root, fmt.Sprintf("cpu%d", core), "cpufreq", name)
}

func readKilohertz(path string) (float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return parseKilohertz(string(data))
}

func parseKilohertz(value string) (float64, error) {
	khz, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, err
	}
	return khz / kilohertzPerMegahertz, nil
}

func parseVcgencmd(output string) (float64, error) {
	_, value, ok := strings.Cut(strings.TrimSpace(output), vcgencmdSeparator)
	if !ok {
		return 0, fmt.Errorf("unexpected vcgencmd output %q", output)
	}
	hz, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0, err
	}
	return hz / hertzPerMegahertz, nil
}

func runVcgencmd() (string, error) {
	output, err := exec.Command("vcgencmd", "measure_clock", "arm").Output()
	return string(output), err
}
