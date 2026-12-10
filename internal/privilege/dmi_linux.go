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

package privilege

// Reference documentation:
// https://git.kernel.org/pub/scm/linux/kernel/git/torvalds/linux.git/tree/Documentation/ABI/testing/sysfs-firmware-dmi-tables
// https://www.dmtf.org/sites/default/files/standards/documents/DSP0134_3.7.0.pdf

import (
	"errors"
	"fmt"
	"io"
	"os"
)

var dmiTablesDir = "/sys/firmware/dmi/tables/"

const (
	dmiEntryFile = "smbios_entry_point"
	dmiTableFile = "DMI"
)

var (
	errDMIEntryTooLarge = errors.New("dmi entry point exceeds the SMBIOS limit")
	errDMITableTooLarge = errors.New("dmi table exceeds the SMBIOS limit")
)

func (LinuxBackend) ReadDMI() ([]byte, []byte, error) {
	entryPoint, err := readDMIBlob(dmiEntryFile, maxDMIEntrySize, errDMIEntryTooLarge)
	if err != nil {
		return nil, nil, err
	}
	table, err := readDMIBlob(dmiTableFile, maxDMITableSize, errDMITableTooLarge)
	if err != nil {
		return nil, nil, err
	}
	return entryPoint, table, nil
}

func readDMIBlob(name string, limit int, tooLarge error) ([]byte, error) {
	file, err := os.Open(dmiTablesDir + name)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("%s is empty", name)
	}
	if len(data) > limit {
		return nil, tooLarge
	}
	return data, nil
}
