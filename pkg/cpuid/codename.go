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

// Reference documentation:
// https://github.com/anrieff/libcpuid

package cpuid

import "sort"

//go:generate go run ./gen

type CodenameEntry struct {
	Vendor     Vendor
	Family     uint32
	Model      uint32
	Pattern    string
	Name       string
	Technology string
}

func LookupCodename(vendor Vendor, family, model uint32, brand string) (CodenameEntry, bool) {
	low := sort.Search(len(codenames), func(index int) bool {
		entry := codenames[index]
		if entry.Vendor != vendor {
			return entry.Vendor > vendor
		}
		if entry.Family != family {
			return entry.Family > family
		}
		return entry.Model >= model
	})
	best := CodenameEntry{}
	found := false
	for index := low; index < len(codenames); index++ {
		entry := codenames[index]
		if entry.Vendor != vendor || entry.Family != family || entry.Model != model {
			break
		}
		if entry.Pattern == "" {
			if !found {
				best = entry
				found = true
			}
			continue
		}
		if !matchesPattern(entry.Pattern, brand) {
			continue
		}
		if !found || len(entry.Pattern) > len(best.Pattern) {
			best = entry
			found = true
		}
	}
	return best, found
}

func matchesPattern(pattern, brand string) bool {
	return len(pattern) == 0 || containsFold(brand, pattern)
}

func containsFold(value, pattern string) bool {
	if len(pattern) > len(value) {
		return false
	}
	for start := 0; start+len(pattern) <= len(value); start++ {
		if equalsFold(value[start:start+len(pattern)], pattern) {
			return true
		}
	}
	return false
}

func equalsFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for index := 0; index < len(a); index++ {
		lowerA := a[index]
		lowerB := b[index]
		if 'A' <= lowerA && lowerA <= 'Z' {
			lowerA += 'a' - 'A'
		}
		if 'A' <= lowerB && lowerB <= 'Z' {
			lowerB += 'a' - 'A'
		}
		if lowerA != lowerB {
			return false
		}
	}
	return true
}

func Codenames() []CodenameEntry {
	entries := make([]CodenameEntry, len(codenames))
	copy(entries, codenames)
	return entries
}
