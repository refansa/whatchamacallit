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

import (
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

type Sources struct {
	Direct func() ([]byte, []byte, error)
	Helper func() ([]byte, []byte, error)
}

func Read() (*Table, error) {
	return ReadWith(Sources{
		Direct: readTables,
		Helper: readHelperTables,
	})
}

func ReadWith(sources Sources) (*Table, error) {
	entryPoint, data, err := sources.Direct()
	if err == nil {
		return parseTable(entryPoint, data)
	}
	if !errors.Is(err, fs.ErrPermission) {
		return nil, err
	}
	entryPoint, data, helperErr := sources.Helper()
	if helperErr != nil {
		return nil, fmt.Errorf("%w (%w): %w", ErrHelperUnavailable, helperErr, err)
	}
	return parseTable(entryPoint, data)
}

func readTables() ([]byte, []byte, error) {
	return readTablesFrom(tablesPath)
}

func readTablesFrom(dir string) ([]byte, []byte, error) {
	data, err := os.ReadFile(dir + structureFile)
	if err != nil {
		return nil, nil, err
	}
	entryPoint, readErr := os.ReadFile(dir + entryPointFile)
	if readErr == nil {
		return entryPoint, data, nil
	}
	return nil, data, nil
}

func readHelperTables() ([]byte, []byte, error) {
	return privilege.NewClient().ReadDMI()
}

func parseTable(entryPoint, data []byte) (*Table, error) {
	table, err := Parse(data)
	if err != nil {
		return nil, err
	}
	if version := entryPointVersion(entryPoint); version != "" {
		table.Version = version
	}
	return table, nil
}
