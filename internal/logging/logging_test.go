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

package logging_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/logging"
)

func TestLevelFiltering(t *testing.T) {
	var out bytes.Buffer
	logger := logging.New(slog.LevelWarn, &out, nil)
	logger.Debug("dropped debug", "source", "test")
	logger.Info("dropped info", "source", "test")
	logger.Warn("kept warn", "source", "test")
	logger.Error("kept error", "source", "test")
	lines := out.String()
	if strings.Contains(lines, "dropped") {
		t.Fatalf("lines below the threshold were written: %q", lines)
	}
	if !strings.Contains(lines, `level=warn msg="kept warn" source=test`) {
		t.Errorf("warn line = %q", lines)
	}
	if !strings.Contains(lines, `level=error msg="kept error"`) {
		t.Errorf("error line = %q", lines)
	}
	if strings.Contains(lines, "time=") {
		t.Errorf("time attribute was not removed: %q", lines)
	}
}

func TestVerboseLevelName(t *testing.T) {
	var out bytes.Buffer
	logger := logging.New(logging.LevelVerbose, &out, nil)
	logger.Debug("debug message", "source", "test")
	logger.Log(t.Context(), logging.LevelVerbose, "verbose message", "source", "test")
	if !strings.Contains(out.String(), `level=debug msg="debug message"`) {
		t.Errorf("debug line = %q", out.String())
	}
	if !strings.Contains(out.String(), `level=verbose msg="verbose message"`) {
		t.Errorf("verbose line = %q", out.String())
	}
}

func TestMirrorReceivesWarningsOnly(t *testing.T) {
	var file bytes.Buffer
	var mirror bytes.Buffer
	logger := logging.New(logging.LevelVerbose, &file, &mirror)
	logger.Debug("file only", "source", "test")
	logger.Warn("both", "source", "test")
	if !strings.Contains(file.String(), "file only") {
		t.Errorf("file lost the debug line: %q", file.String())
	}
	if strings.Contains(mirror.String(), "file only") {
		t.Errorf("mirror received a debug line: %q", mirror.String())
	}
	if !strings.Contains(mirror.String(), "both") {
		t.Errorf("mirror lost the warn line: %q", mirror.String())
	}
}

func TestAttributesSurvive(t *testing.T) {
	var out bytes.Buffer
	logger := logging.New(slog.LevelDebug, &out, nil)
	logger.Warn("affinity unavailable", "source", "pkg/bench", "worker", 3)
	if !strings.Contains(out.String(), "worker=3") {
		t.Errorf("worker attribute missing: %q", out.String())
	}
}
