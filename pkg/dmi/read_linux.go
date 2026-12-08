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

package dmi

// Reference documentation:
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/ABI/testing/sysfs-firmware-dmi-tables
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/ABI/testing/sysfs-firmware-dmi-entries

import (
	"os"
	"strings"
)

const (
	tablesPath     = "/sys/firmware/dmi/tables/"
	entryPointFile = "smbios_entry_point"
	structureFile  = "DMI"
	dmiIDPath      = "/sys/devices/virtual/dmi/id/"
)

func Read() (*Table, error) {
	data, err := os.ReadFile(tablesPath + structureFile)
	if err != nil {
		return nil, err
	}
	table, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if entryPoint, err := os.ReadFile(tablesPath + entryPointFile); err == nil {
		table.Version = entryPointVersion(entryPoint)
	}
	return table, nil
}

func FallbackBoard() (Board, bool) {
	board := Board{
		Manufacturer: readDMIFile("board_vendor"),
		Model:        readDMIFile("board_name"),
		Revision:     readDMIFile("board_version"),
	}
	present := board.Manufacturer != "" || board.Model != "" || board.Revision != ""
	return board, present
}

func FallbackBIOS() (BIOS, bool) {
	bios := BIOS{
		Vendor:  readDMIFile("bios_vendor"),
		Version: readDMIFile("bios_version"),
		Date:    readDMIFile("bios_date"),
	}
	present := bios.Vendor != "" || bios.Version != "" || bios.Date != ""
	return bios, present
}

func readDMIFile(name string) string {
	data, err := os.ReadFile(dmiIDPath + name)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}
