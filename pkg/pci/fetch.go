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
// https://raw.githubusercontent.com/pciutils/pciutils/master/update-pciids.sh

package pci

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/refansa/whatchamacallit/internal/version"
)

const (
	fetchURL              = "https://pci-ids.ucw.cz/v2.2/pci.ids"
	fetchTimeout          = 30 * time.Second
	maxTableSize          = 16 << 20
	cacheDirMode          = 0o755
	tableFileMode         = 0o644
	tempFilePattern       = "pci.ids-*"
	userAgentName         = "whatchamacallit/"
	headerETag            = "ETag"
	headerLastModified    = "Last-Modified"
	headerIfNoneMatch     = "If-None-Match"
	headerIfModifiedSince = "If-Modified-Since"
	statusOK              = http.StatusOK
	statusNotModified     = http.StatusNotModified
	metaJSONSuffix        = "\n"
)

var (
	errTableTooLarge = errors.New("pci.ids response exceeded size limit")
	fetchEndpoint    = fetchURL
)

type Result struct {
	Path        string
	Version     string
	Fetched     time.Time
	NotModified bool
}

type cacheMeta struct {
	ETag         string    `json:"etag"`
	LastModified string    `json:"last_modified"`
	Version      string    `json:"version"`
	Date         string    `json:"date"`
	FetchedAt    time.Time `json:"fetched_at"`
}

func DefaultClient() *http.Client {
	return &http.Client{
		Timeout: fetchTimeout,
	}
}

func Fetch(ctx context.Context, client *http.Client, dir string) (Result, error) {
	if err := os.MkdirAll(dir, cacheDirMode); err != nil {
		return Result{}, err
	}
	meta, metaErr := readMeta(dir)
	if metaErr != nil && !errors.Is(metaErr, os.ErrNotExist) {
		return Result{}, metaErr
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchEndpoint, nil)
	if err != nil {
		return Result{}, err
	}
	request.Header.Set("User-Agent", userAgentName+version.Version())
	if meta.ETag != "" {
		request.Header.Set(headerIfNoneMatch, meta.ETag)
	}
	if meta.LastModified != "" {
		request.Header.Set(headerIfModifiedSince, meta.LastModified)
	}
	response, err := client.Do(request)
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = response.Body.Close() }()
	path := filepath.Join(dir, tableFileName)
	if response.StatusCode == statusNotModified {
		meta.FetchedAt = time.Now()
		if err := writeMeta(dir, &meta); err != nil {
			return Result{}, err
		}
		return Result{
			Path:        path,
			Version:     meta.Version,
			Fetched:     meta.FetchedAt,
			NotModified: true,
		}, nil
	}
	if response.StatusCode != statusOK {
		return Result{}, fmt.Errorf("pci.ids fetch: %s", response.Status)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxTableSize+1))
	if err != nil {
		return Result{}, err
	}
	if len(body) > maxTableSize {
		return Result{}, errTableTooLarge
	}
	names, err := parseNames(bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	if len(names.vendors) == 0 {
		return Result{}, ErrNamesUnavailable
	}
	if err := writeAtomic(dir, tableFileName, body); err != nil {
		return Result{}, err
	}
	meta = cacheMeta{
		ETag:         response.Header.Get(headerETag),
		LastModified: response.Header.Get(headerLastModified),
		Version:      names.version,
		Date:         names.date,
		FetchedAt:    time.Now(),
	}
	if err := writeMeta(dir, &meta); err != nil {
		return Result{}, err
	}
	return Result{
		Path:    path,
		Version: meta.Version,
		Fetched: meta.FetchedAt,
	}, nil
}

func readMeta(dir string) (cacheMeta, error) {
	var meta cacheMeta
	data, err := os.ReadFile(filepath.Join(dir, metaFileName))
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return cacheMeta{}, err
	}
	return meta, nil
}

func writeMeta(dir string, meta *cacheMeta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	return writeAtomic(dir, metaFileName, append(data, metaJSONSuffix...))
}

func writeAtomic(dir, name string, data []byte) error {
	file, err := os.CreateTemp(dir, tempFilePattern)
	if err != nil {
		return err
	}
	temp := file.Name()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		_ = os.Remove(temp)
		return err
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(temp)
		return err
	}
	if err := os.Chmod(temp, tableFileMode); err != nil {
		_ = os.Remove(temp)
		return err
	}
	return os.Rename(temp, filepath.Join(dir, name))
}
