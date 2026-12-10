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

package gpu

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	linkSpeedTolerance = 0.01
	activeProfileMark  = "*"
	widthPrefix        = "x"
)

type pcieSpeed struct {
	speed      float64
	generation int
}

var pcieSpeeds = []pcieSpeed{
	{
		speed:      2.5,
		generation: 1,
	},
	{
		speed:      5,
		generation: 2,
	},
	{
		speed:      8,
		generation: 3,
	},
	{
		speed:      16,
		generation: 4,
	},
	{
		speed:      32,
		generation: 5,
	},
	{
		speed:      64,
		generation: 6,
	},
}

type Link struct {
	CurrentGeneration int
	CurrentWidth      int
	MaximumGeneration int
	MaximumWidth      int
}

func (l Link) CurrentKnown() bool {
	return l.CurrentGeneration > 0 && l.CurrentWidth > 0
}

func (l Link) MaximumKnown() bool {
	return l.MaximumGeneration > 0 && l.MaximumWidth > 0
}

func (l Link) Text() (string, bool) {
	if !l.CurrentKnown() {
		return "", false
	}
	text := "PCIe " + generationText(l.CurrentGeneration, l.CurrentWidth) + " (current)"
	if l.MaximumKnown() {
		text += " / " + generationText(l.MaximumGeneration, l.MaximumWidth) + " (max)"
	}
	return text, true
}

func generationText(generation, width int) string {
	return fmt.Sprintf("Gen%dx%d", generation, width)
}

func generationForSpeed(text string) int {
	value, ok := parseLeadingFloat(text)
	if !ok {
		return 0
	}
	for _, entry := range pcieSpeeds {
		if math.Abs(entry.speed-value) <= linkSpeedTolerance {
			return entry.generation
		}
	}
	return 0
}

func parseLeadingFloat(text string) (float64, bool) {
	trimmed := strings.TrimSpace(text)
	end := 0
	for end < len(trimmed) {
		char := trimmed[end]
		if (char < '0' || char > '9') && char != '.' {
			break
		}
		end++
	}
	if end == 0 {
		return 0, false
	}
	value, err := strconv.ParseFloat(trimmed[:end], 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func activeProfile(lines []string) (string, int, bool) {
	for _, line := range lines {
		if !strings.Contains(line, activeProfileMark) {
			continue
		}
		speed, width, ok := profileFields(line)
		if ok {
			return speed, width, true
		}
	}
	return "", 0, false
}

func profileFields(line string) (string, int, bool) {
	parts := strings.Split(line, ",")
	if len(parts) != 2 {
		return "", 0, false
	}
	speed := strings.TrimSpace(strings.SplitN(parts[0], ":", 2)[1])
	width := strings.TrimSpace(parts[1])
	width = strings.TrimSuffix(width, activeProfileMark)
	fields := strings.Fields(width)
	if len(fields) == 0 {
		return "", 0, false
	}
	widthText := strings.TrimPrefix(fields[0], widthPrefix)
	value, err := strconv.Atoi(widthText)
	if err != nil {
		return "", 0, false
	}
	return speed, value, true
}
