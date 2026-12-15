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
// https://pci-ids.ucw.cz/
// https://github.com/pciutils/pciids

package pci

import (
	_ "embed"
	"strings"
	"time"
)

//go:embed data/pci.ids
var embeddedTable string

const (
	embeddedVersion   = "2026.12.12"
	summaryDateLayout = "2006-01-02"

	sourceEmbedded = "embedded"
	sourceCached   = "cached"
)

type Info struct {
	Names   *Names
	Source  string
	Version string
	Fetched time.Time
}

func loadEmbedded() (*Names, error) {
	return parseNames(strings.NewReader(embeddedTable))
}

func Version() string {
	return embeddedVersion
}

func (i Info) Summary() string {
	if i.Version == "" {
		return i.Source
	}
	if i.Source == sourceCached {
		if i.Fetched.IsZero() {
			return "cached " + i.Version
		}
		return "cached " + i.Version + " (" + i.Fetched.Format(summaryDateLayout) + ")"
	}
	return i.Source + " " + i.Version
}
