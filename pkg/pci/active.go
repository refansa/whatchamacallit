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
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

const (
	cacheDirName  = "whatchamacallit"
	metaFileName  = "pci.ids.meta.json"
	tableFileName = "pci.ids"
)

var (
	activeOnce   sync.Once
	activeInfo   Info
	activeErr    error
	cacheDirFunc = CacheDir
)

func CacheDir() (string, error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, cacheDirName), nil
}

func Active() (Info, error) {
	activeOnce.Do(func() {
		activeInfo, activeErr = resolve()
	})
	return activeInfo, activeErr
}

func resolve() (Info, error) {
	if dir, err := cacheDirFunc(); err == nil {
		if info, ok := loadCached(dir); ok {
			return info, nil
		}
	}
	names, err := loadEmbedded()
	if err != nil {
		return Info{}, ErrNamesUnavailable
	}
	info := Info{
		Names:   names,
		Source:  sourceEmbedded,
		Version: names.version,
	}
	if info.Version == "" {
		info.Version = embeddedVersion
	}
	return info, nil
}

func loadCached(dir string) (Info, bool) {
	path := filepath.Join(dir, tableFileName)
	names, err := LoadNames(path)
	if err != nil {
		if !os.IsNotExist(err) {
			slog.Warn("ignore cached pci.ids", "path", path, "err", err)
		}
		return Info{}, false
	}
	if len(names.vendors) == 0 {
		slog.Warn("ignore empty cached pci.ids", "path", path)
		return Info{}, false
	}
	meta, err := readMeta(dir)
	if err != nil && !os.IsNotExist(err) {
		slog.Warn("read pci.ids cache metadata", "path", path, "err", err)
	}
	info := Info{
		Names:   names,
		Source:  sourceCached,
		Version: names.version,
		Fetched: meta.FetchedAt,
	}
	if info.Version == "" {
		info.Version = meta.Version
	}
	return info, true
}
