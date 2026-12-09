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

package topology

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type cpuFixture struct {
	index    int
	core     int
	pkg      int
	siblings string
	coreType string
}

func writeCPUTree(t *testing.T, root string, cpus []cpuFixture) {
	t.Helper()
	for _, cpu := range cpus {
		dir := filepath.Join(root, "cpu"+strconv.Itoa(cpu.index), "topology")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "core_id"), strconv.Itoa(cpu.core))
		writeFile(t, filepath.Join(dir, "physical_package_id"), strconv.Itoa(cpu.pkg))
		writeFile(t, filepath.Join(dir, "thread_siblings_list"), cpu.siblings)
		if cpu.coreType != "" {
			writeFile(t, filepath.Join(dir, "core_type"), cpu.coreType)
		}
	}
}

func writeFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadSysfsTwoCores(t *testing.T) {
	root := t.TempDir()
	writeCPUTree(t, root, []cpuFixture{
		{
			index:    0,
			core:     0,
			pkg:      0,
			siblings: "0",
			coreType: "general",
		},
		{
			index:    1,
			core:     1,
			pkg:      0,
			siblings: "1",
			coreType: "general",
		},
	})

	value, err := readSysfs(root)
	if err != nil {
		t.Fatalf("readSysfs returned %v", err)
	}
	if value.Cores != 2 || value.Threads != 2 || value.Sockets != 1 {
		t.Errorf("topology = %+v", value)
	}
	if value.Cores > value.Threads {
		t.Errorf("cores %d exceed threads %d", value.Cores, value.Threads)
	}
	if value.SMT() {
		t.Error("SMT = true for an equal core and thread count")
	}
	assertSingleGeneralType(t, &value)
}

func TestReadSysfsSixteenCores(t *testing.T) {
	root := t.TempDir()
	cpus := make([]cpuFixture, 0, 32)
	for core := 0; core < 16; core++ {
		first := core * 2
		last := first + 1
		cpus = append(
			cpus,
			cpuFixture{
				index:    first,
				core:     core,
				pkg:      0,
				siblings: fmt.Sprintf("%d-%d", first, last),
				coreType: "general",
			},
			cpuFixture{
				index:    last,
				core:     core,
				pkg:      0,
				siblings: fmt.Sprintf("%d-%d", first, last),
				coreType: "general",
			},
		)
	}
	writeCPUTree(t, root, cpus)

	value, err := readSysfs(root)
	if err != nil {
		t.Fatalf("readSysfs returned %v", err)
	}
	if value.Cores != 16 || value.Threads != 32 || value.Sockets != 1 {
		t.Errorf("topology = %+v", value)
	}
	if value.Cores > value.Threads {
		t.Errorf("cores %d exceed threads %d", value.Cores, value.Threads)
	}
	if !value.SMT() {
		t.Error("SMT = false for two threads per core")
	}
	assertSingleGeneralType(t, &value)
}

func TestReadCPUInfoFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cpuinfo")
	content := "processor\t: 0\nphysical id\t: 0\ncore id\t\t: 0\ncpu cores\t: 2\n\n" +
		"processor\t: 1\nphysical id\t: 0\ncore id\t\t: 1\ncpu cores\t: 2\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	value, err := readCPUInfo(path)
	if err != nil {
		t.Fatalf("readCPUInfo returned %v", err)
	}
	if value.Cores != 2 || value.Threads != 2 || value.Sockets != 1 {
		t.Errorf("topology = %+v", value)
	}
	assertSingleGeneralType(t, &value)
}

func TestReadSysfsSkipsNonCPUEntries(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "cpufreq"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeCPUTree(t, root, []cpuFixture{
		{
			index:    0,
			core:     0,
			pkg:      0,
			siblings: "0",
			coreType: "general",
		},
	})

	value, err := readSysfs(root)
	if err != nil {
		t.Fatalf("readSysfs returned %v", err)
	}
	if value.Cores != 1 || value.Threads != 1 {
		t.Errorf("topology = %+v", value)
	}
}

func TestReadSysfsHybrid(t *testing.T) {
	root := t.TempDir()
	writeCPUTree(t, root, []cpuFixture{
		{
			index:    0,
			core:     0,
			pkg:      0,
			siblings: "0",
			coreType: "performance",
		},
		{
			index:    1,
			core:     1,
			pkg:      0,
			siblings: "1",
			coreType: "performance",
		},
		{
			index:    2,
			core:     2,
			pkg:      0,
			siblings: "2",
			coreType: "efficiency",
		},
		{
			index:    3,
			core:     3,
			pkg:      0,
			siblings: "3",
			coreType: "efficiency",
		},
	})

	value, err := readSysfs(root)
	if err != nil {
		t.Fatalf("readSysfs returned %v", err)
	}
	if len(value.Types) != 2 {
		t.Fatalf("types = %+v", value.Types)
	}
	performance := value.Types[0]
	if performance.Purpose != PurposePerformance || performance.Cores != 2 ||
		performance.Threads != 2 || performance.FirstCPU != 0 {
		t.Errorf("performance type = %+v", performance)
	}
	efficiency := value.Types[1]
	if efficiency.Purpose != PurposeEfficiency || efficiency.Cores != 2 ||
		efficiency.Threads != 2 || efficiency.FirstCPU != 2 {
		t.Errorf("efficiency type = %+v", efficiency)
	}
}

func TestReadSysfsSingleTypeIsGeneral(t *testing.T) {
	root := t.TempDir()
	writeCPUTree(t, root, []cpuFixture{
		{
			index:    0,
			core:     0,
			pkg:      0,
			siblings: "0",
			coreType: "performance",
		},
		{
			index:    1,
			core:     1,
			pkg:      0,
			siblings: "1",
			coreType: "performance",
		},
	})

	value, err := readSysfs(root)
	if err != nil {
		t.Fatalf("readSysfs returned %v", err)
	}
	assertSingleGeneralType(t, &value)
}

func assertSingleGeneralType(t *testing.T, value *Topology) {
	t.Helper()
	if len(value.Types) != 1 {
		t.Fatalf("types = %+v", value.Types)
	}
	coreType := value.Types[0]
	if coreType.Purpose != PurposeGeneral {
		t.Errorf("purpose = %q", coreType.Purpose)
	}
	if coreType.Cores != value.Cores || coreType.Threads != value.Threads {
		t.Errorf("type counts = %+v, topology = %+v", coreType, value)
	}
	if coreType.FirstCPU != 0 {
		t.Errorf("first cpu = %d", coreType.FirstCPU)
	}
}
