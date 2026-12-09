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

// Reference documentation:
// https://www.kernel.org/doc/html/latest/admin-guide/cputopology.html
// https://www.kernel.org/doc/html/latest/arch/x86/cpuinfo.html

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/refansa/whatchamacallit/pkg/cpuid"
)

const (
	cpuRootPath         = "/sys/devices/system/cpu"
	cpuInfoPath         = "/proc/cpuinfo"
	topologyDir         = "topology"
	coreIDFile          = "core_id"
	packageIDFile       = "physical_package_id"
	siblingsFile        = "thread_siblings_list"
	coreTypeFile        = "core_type"
	cpuPrefix           = "cpu"
	coreKeySeparator    = ":"
	coreTypePerformance = "1"
	coreTypeEfficiency  = "2"
	coreTypeLowPower    = "3"
)

func Read() (Topology, error) {
	if value, err := readSysfs(cpuRootPath); err == nil {
		return value, nil
	}
	return readCPUInfo(cpuInfoPath)
}

func readSysfs(root string) (Topology, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return Topology{}, err
	}
	indices := make([]int, 0, len(entries))
	for _, entry := range entries {
		index, ok := cpuIndex(entry.Name())
		if !ok {
			continue
		}
		indices = append(indices, index)
	}
	sort.Ints(indices)
	if len(indices) == 0 {
		return Topology{}, errors.New("no cpu entries")
	}
	topology := Topology{
		Threads:   len(indices),
		CoreOf:    make([]int, 0, len(indices)),
		PackageOf: make([]int, 0, len(indices)),
	}
	cores := make(map[string]int, len(indices))
	packages := make(map[int]int, 2)
	for _, index := range indices {
		path := filepath.Join(root, cpuPrefix+strconv.Itoa(index), topologyDir)
		coreID, err := readInt(filepath.Join(path, coreIDFile))
		if err != nil {
			return Topology{}, err
		}
		packageID, err := readInt(filepath.Join(path, packageIDFile))
		if err != nil {
			return Topology{}, err
		}
		if _, err := os.ReadFile(filepath.Join(path, siblingsFile)); err != nil {
			return Topology{}, err
		}
		key := strconv.Itoa(packageID) + coreKeySeparator + strconv.Itoa(coreID)
		coreIndex, ok := cores[key]
		if !ok {
			coreIndex = len(cores)
			cores[key] = coreIndex
		}
		topology.CoreOf = append(topology.CoreOf, coreIndex)
		topology.PackageOf = append(topology.PackageOf, packageID)
		if _, ok := packages[packageID]; !ok {
			packages[packageID] = len(packages)
		}
	}
	topology.Cores = len(cores)
	topology.Sockets = len(packages)
	purposes := readSysfsTypes(root, indices)
	if purposes == nil {
		purposes = kindPurposes(detectCoreKinds(indices))
	}
	topology.Types = buildTypes(indices, purposes, topology.CoreOf)
	return topology, nil
}

func readSysfsTypes(root string, indices []int) []string {
	purposes := make([]string, len(indices))
	for position, index := range indices {
		data, err := os.ReadFile(filepath.Join(root, cpuPrefix+strconv.Itoa(index), topologyDir, coreTypeFile))
		if err != nil {
			return nil
		}
		purposes[position] = coreTypePurpose(strings.TrimSpace(string(data)))
	}
	return purposes
}

func coreTypePurpose(value string) string {
	switch strings.ToLower(value) {
	case "performance", coreTypePerformance:
		return PurposePerformance
	case "efficiency", coreTypeEfficiency:
		return PurposeEfficiency
	case "low_power", "low-power", "low power", coreTypeLowPower:
		return PurposeLowPowerEfficiency
	default:
		return PurposeGeneral
	}
}

var detectCoreKinds = queryCoreKinds

func queryCoreKinds(indices []int) []cpuid.CoreKind {
	kinds := make([]cpuid.CoreKind, len(indices))
	if cpuid.DetectVendor() != cpuid.VendorIntel {
		return kinds
	}
	if cpuid.HybridCoreKind() == cpuid.CoreKindGeneral {
		return kinds
	}
	for position, index := range indices {
		kinds[position] = pinnedCoreKind(index)
	}
	return kinds
}

func pinnedCoreKind(index int) cpuid.CoreKind {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var original unix.CPUSet
	if err := unix.SchedGetaffinity(0, &original); err != nil {
		return cpuid.CoreKindGeneral
	}
	defer func() {
		_ = unix.SchedSetaffinity(0, &original)
	}()
	var mask unix.CPUSet
	mask.Zero()
	mask.Set(index)
	if err := unix.SchedSetaffinity(0, &mask); err != nil {
		return cpuid.CoreKindGeneral
	}
	return cpuid.HybridCoreKind()
}

func kindPurposes(kinds []cpuid.CoreKind) []string {
	purposes := make([]string, len(kinds))
	for position, kind := range kinds {
		purposes[position] = purposeForKind(kind)
	}
	return purposes
}

func purposeForKind(kind cpuid.CoreKind) string {
	switch kind {
	case cpuid.CoreKindPerformance:
		return PurposePerformance
	case cpuid.CoreKindEfficiency:
		return PurposeEfficiency
	case cpuid.CoreKindLowPowerEfficiency:
		return PurposeLowPowerEfficiency
	default:
		return PurposeGeneral
	}
}

func readCPUInfo(path string) (Topology, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Topology{}, err
	}
	blocks := strings.Split(string(data), "\n\n")
	topology := Topology{}
	cores := make(map[string]int, len(blocks))
	packages := make(map[int]int, 2)
	defaultCores := 0
	firstCPU := -1
	for _, block := range blocks {
		fields := cpuInfoFields(block)
		if _, ok := fields["processor"]; !ok {
			continue
		}
		if index, err := strconv.Atoi(fields["processor"]); err == nil {
			if firstCPU < 0 || index < firstCPU {
				firstCPU = index
			}
		}
		packageID, err := strconv.Atoi(fields["physical id"])
		if err != nil {
			packageID = 0
		}
		coreID, err := strconv.Atoi(fields["core id"])
		perSocket, perSocketErr := strconv.Atoi(fields["cpu cores"])
		if perSocketErr == nil && perSocket > defaultCores {
			defaultCores = perSocket
		}
		key := strconv.Itoa(packageID) + coreKeySeparator
		if err != nil {
			key += fields["processor"]
		} else {
			key += strconv.Itoa(coreID)
		}
		coreIndex, ok := cores[key]
		if !ok {
			coreIndex = len(cores)
			cores[key] = coreIndex
		}
		topology.CoreOf = append(topology.CoreOf, coreIndex)
		topology.PackageOf = append(topology.PackageOf, packageID)
		packages[packageID] = 0
	}
	if len(topology.CoreOf) == 0 {
		return Topology{}, errors.New("no processors")
	}
	topology.Threads = len(topology.CoreOf)
	topology.Cores = len(cores)
	if len(packages) == 1 && defaultCores > topology.Cores {
		topology.Cores = defaultCores
	}
	topology.Sockets = len(packages)
	if firstCPU < 0 {
		firstCPU = 0
	}
	topology.Types = []CoreType{
		{
			Purpose:  PurposeGeneral,
			Cores:    topology.Cores,
			Threads:  topology.Threads,
			FirstCPU: firstCPU,
		},
	}
	return topology, nil
}

func cpuInfoFields(block string) map[string]string {
	fields := make(map[string]string, 8)
	for _, line := range strings.Split(block, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return fields
}

func cpuIndex(name string) (int, bool) {
	if !strings.HasPrefix(name, cpuPrefix) {
		return 0, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(name, cpuPrefix))
	if err != nil || index < 0 {
		return 0, false
	}
	return index, true
}

func readInt(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(string(data)))
}
