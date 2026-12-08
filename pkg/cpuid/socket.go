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

import "strings"

type SocketEntry struct {
	Vendor   Vendor
	Codename string
	Model    string
	Socket   string
}

func SocketFor(vendor Vendor, codename, brand string) (string, bool) {
	for _, entry := range socketRows {
		if entry.Vendor != vendor {
			continue
		}
		codenameDefined := entry.Codename != ""
		modelDefined := entry.Model != ""
		codenameMatches := codenameDefined && strings.Contains(codename, entry.Codename)
		modelMatches := modelDefined && strings.Contains(brand, entry.Model)
		if (codenameMatches && modelMatches) ||
			(codenameMatches && !modelDefined) ||
			(!codenameDefined && modelMatches) {
			return entry.Socket, true
		}
	}
	return "", false
}

func Sockets() []SocketEntry {
	entries := make([]SocketEntry, len(socketRows))
	copy(entries, socketRows)
	return entries
}
