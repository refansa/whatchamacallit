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

package cache

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

func writeCacheIndex(t *testing.T, root string, index, level int, kind, size string, line, assoc int, shared string) {
	t.Helper()
	dir := filepath.Join(root, fmt.Sprintf("index%d", index))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeCacheFile(t, filepath.Join(dir, cacheLevelFile), strconv.Itoa(level))
	writeCacheFile(t, filepath.Join(dir, cacheTypeFile), kind)
	writeCacheFile(t, filepath.Join(dir, cacheSizeFile), size)
	writeCacheFile(t, filepath.Join(dir, cacheLineFile), strconv.Itoa(line))
	writeCacheFile(t, filepath.Join(dir, cacheAssocFile), strconv.Itoa(assoc))
	writeCacheFile(t, filepath.Join(dir, cacheSharedFile), shared)
}

func writeCacheFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(value+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadSysfsLevels(t *testing.T) {
	root := t.TempDir()
	writeCacheIndex(t, root, 0, 1, cacheDataLabel, "32K", 64, 8, "0-1")
	writeCacheIndex(t, root, 1, 1, cacheInstruction, "32K", 64, 8, "0-1")
	writeCacheIndex(t, root, 2, 2, cacheUnified, "512K", 64, 8, "0-3")

	levels, err := ReadSysfs(root)
	if err != nil {
		t.Fatalf("ReadSysfs returned %v", err)
	}
	if len(levels) != 3 {
		t.Fatalf("levels = %d", len(levels))
	}
	assertLevel(t, levels[0], Level{
		Depth:     1,
		Kind:      Data,
		SizeKB:    32,
		Instances: runtime.NumCPU() / 2,
		Assoc:     8,
		LineSize:  64,
	})
	assertLevel(t, levels[2], Level{
		Depth:     2,
		Kind:      Unified,
		SizeKB:    512,
		Instances: runtime.NumCPU() / 4,
		Assoc:     8,
		LineSize:  64,
	})
}

func TestReadSysfsMegaBytes(t *testing.T) {
	root := t.TempDir()
	writeCacheIndex(t, root, 0, 3, cacheUnified, "16M", 64, 16, "0-15")

	levels, err := ReadSysfs(root)
	if err != nil {
		t.Fatalf("ReadSysfs returned %v", err)
	}
	if levels[0].SizeKB != 16384 {
		t.Errorf("size = %d", levels[0].SizeKB)
	}
}

func TestWithSysfsInstances(t *testing.T) {
	levels := []Level{
		{
			Depth:     3,
			Kind:      Unified,
			Instances: 1,
		},
	}
	sysfs := []Level{
		{
			Depth:     3,
			Kind:      Unified,
			Instances: 2,
		},
	}
	value := WithSysfsInstances(levels, sysfs)
	if value[0].Instances != 2 {
		t.Errorf("instances = %d", value[0].Instances)
	}
}

func TestSharedCountRange(t *testing.T) {
	cases := []struct {
		list string
		want int
	}{
		{
			list: "0",
			want: 1,
		},
		{
			list: "0-3",
			want: 4,
		},
		{
			list: "0-1,8-11",
			want: 6,
		},
	}
	for _, testCase := range cases {
		if got := sharedCount(testCase.list); got != testCase.want {
			t.Errorf("sharedCount(%q) = %d, want %d", testCase.list, got, testCase.want)
		}
	}
}
