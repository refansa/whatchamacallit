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

import "sort"

type coreTypeGroup struct {
	purpose string
	cores   map[int]struct{}
	threads int
	first   int
}

func buildTypes(indices []int, purposes []string, coreOf []int) []CoreType {
	groups := make(map[string]*coreTypeGroup, len(purposes))
	for position, index := range indices {
		purpose := PurposeGeneral
		if position < len(purposes) && purposes[position] != "" {
			purpose = purposes[position]
		}
		group, ok := groups[purpose]
		if !ok {
			group = &coreTypeGroup{
				purpose: purpose,
				cores:   make(map[int]struct{}, 1),
				first:   index,
			}
			groups[purpose] = group
		}
		group.threads++
		if position < len(coreOf) {
			group.cores[coreOf[position]] = struct{}{}
		}
	}
	if len(groups) == 1 {
		for _, group := range groups {
			return []CoreType{
				{
					Purpose:  PurposeGeneral,
					Cores:    len(group.cores),
					Threads:  group.threads,
					FirstCPU: group.first,
				},
			}
		}
	}
	ordered := make([]*coreTypeGroup, 0, len(groups))
	for _, group := range groups {
		ordered = append(ordered, group)
	}
	sort.Slice(ordered, func(left, right int) bool {
		leftRank := purposeRank(ordered[left].purpose)
		rightRank := purposeRank(ordered[right].purpose)
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		return ordered[left].first < ordered[right].first
	})
	result := make([]CoreType, 0, len(ordered))
	for _, group := range ordered {
		result = append(result, CoreType{
			Purpose:  group.purpose,
			Cores:    len(group.cores),
			Threads:  group.threads,
			FirstCPU: group.first,
		})
	}
	return result
}

func purposeRank(purpose string) int {
	switch purpose {
	case PurposePerformance:
		return 0
	case PurposeEfficiency:
		return 1
	case PurposeLowPowerEfficiency:
		return 2
	default:
		return 3
	}
}
