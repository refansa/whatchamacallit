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

package gpu

// Reference documentation:
// https://docs.kernel.org/gpu/drm-uapi.html
// https://www.kernel.org/doc/html/latest/gpu/drm-internals.html

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	drmRoot        = "/sys/class/drm"
	cardPrefix     = "card"
	deviceDir      = "device"
	hwmonDir       = "hwmon"
	statusFile     = "status"
	connectorGlue  = "-"
	connectedState = "connected"
)

func detect() ([]Adapter, error) {
	adapters, err := detectDRM(drmRoot)
	if err == nil && len(adapters) > 0 {
		return finalize(adapters), nil
	}
	return detectPCI()
}

func detectDRM(root string) ([]Adapter, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	cards := make([]string, 0, len(entries))
	for _, entry := range entries {
		if isCardNode(entry.Name()) {
			cards = append(cards, entry.Name())
		}
	}
	sort.Slice(cards, func(left, right int) bool {
		return cardIndex(cards[left]) < cardIndex(cards[right])
	})
	primary := connectedCard(root, cards)
	adapters := make([]Adapter, 0, len(cards))
	for _, card := range cards {
		dir := filepath.Join(root, card)
		device := filepath.Join(dir, deviceDir)
		if _, err := os.Stat(device); err != nil {
			continue
		}
		adapter := Adapter{
			BusID:   busAddress(device),
			Primary: card == primary,
			Paths: AdapterPaths{
				DRM:    dir,
				Device: device,
				Hwmon:  firstHwmon(device),
			},
		}
		sysfsEnrich(&adapter, device)
		adapters = append(adapters, adapter)
	}
	return adapters, nil
}

func isCardNode(name string) bool {
	if !strings.HasPrefix(name, cardPrefix) {
		return false
	}
	_, err := strconv.Atoi(strings.TrimPrefix(name, cardPrefix))
	return err == nil
}

func cardIndex(name string) int {
	value, _ := strconv.Atoi(strings.TrimPrefix(name, cardPrefix))
	return value
}

func connectedCard(root string, cards []string) string {
	for _, card := range cards {
		if cardConnected(root, card) {
			return card
		}
	}
	return ""
}

func cardConnected(root, card string) bool {
	entries, err := os.ReadDir(root)
	if err != nil {
		return false
	}
	prefix := card + connectorGlue
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		status, err := os.ReadFile(filepath.Join(root, entry.Name(), statusFile))
		if err != nil {
			continue
		}
		if strings.TrimSpace(string(status)) == connectedState {
			return true
		}
	}
	return false
}

func busAddress(device string) string {
	resolved, err := filepath.EvalSymlinks(device)
	if err != nil {
		return ""
	}
	return filepath.Base(resolved)
}

func firstHwmon(device string) string {
	entries, err := os.ReadDir(filepath.Join(device, hwmonDir))
	if err != nil || len(entries) == 0 {
		return ""
	}
	return filepath.Join(device, hwmonDir, entries[0].Name())
}
