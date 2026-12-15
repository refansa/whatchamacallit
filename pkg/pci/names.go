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

package pci

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
)

// Reference documentation:
// https://pci-ids.ucw.cz/read/PC
// https://github.com/pciutils/pciids/blob/master/pci.ids

var ErrNamesUnavailable = errors.New("pci.ids name table unavailable")

const (
	versionPrefix     = "#\tVersion:"
	datePrefix        = "#\tDate:"
	vendorShift       = 16
	entryIDLength     = 4
	entryNameOffset   = 4
	subsystemPrefix   = "\t\t"
	devicePrefix      = "\t"
	scannerBufferSize = 64 * 1024
)

type Names struct {
	vendors map[uint16]string
	devices map[uint32]string
	version string
	date    string
}

func (n *Names) Vendor(vendor uint16) (string, bool) {
	if n == nil {
		return "", false
	}
	name, ok := n.vendors[vendor]
	return name, ok
}

func (n *Names) Device(vendor, device uint16) (string, bool) {
	if n == nil {
		return "", false
	}
	name, ok := n.devices[deviceKey(vendor, device)]
	return name, ok
}

func SystemNames() (*Names, error) {
	info, err := Active()
	if err != nil {
		return nil, err
	}
	return info.Names, nil
}

func LoadNames(path string) (*Names, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseNames(file)
}

func parseNames(r io.Reader) (*Names, error) {
	names := &Names{
		vendors: make(map[uint16]string),
		devices: make(map[uint32]string),
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, scannerBufferSize), scannerBufferSize)
	var vendor uint16
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, versionPrefix) {
			names.version = strings.TrimSpace(strings.TrimPrefix(line, versionPrefix))
			continue
		}
		if strings.HasPrefix(line, datePrefix) {
			names.date = strings.TrimSpace(strings.TrimPrefix(line, datePrefix))
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, subsystemPrefix) {
			continue
		}
		if strings.HasPrefix(line, devicePrefix) {
			if vendor == 0 {
				continue
			}
			id, name, ok := parseEntry(line[1:])
			if !ok {
				continue
			}
			names.devices[deviceKey(vendor, id)] = name
			continue
		}
		if classSection(line) {
			vendor = 0
			continue
		}
		id, name, ok := parseEntry(line)
		if !ok {
			continue
		}
		vendor = id
		names.vendors[id] = name
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return names, nil
}

func classSection(line string) bool {
	if len(line) < 2 {
		return false
	}
	switch line[0] {
	case 'C', 'S', 'D':
		return line[1] == ' '
	default:
		return false
	}
}

func parseEntry(line string) (uint16, string, bool) {
	if len(line) <= entryNameOffset {
		return 0, "", false
	}
	name := strings.TrimSpace(line[entryNameOffset:])
	if name == "" {
		return 0, "", false
	}
	value, err := strconv.ParseUint(line[:entryIDLength], 16, 16)
	if err != nil {
		return 0, "", false
	}
	return uint16(value), name, true
}

func deviceKey(vendor, device uint16) uint32 {
	return uint32(vendor)<<vendorShift | uint32(device)
}
