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

package model_test

import (
	"errors"
	"testing"

	"github.com/refansa/whatchamacallit/internal/model"
)

func TestConstructors(t *testing.T) {
	tests := []struct {
		name     string
		value    model.Value
		wantText string
		wantKind model.Kind
		wantFlag bool
	}{
		{
			"known text",
			model.Known("Fedora Linux 45"),
			"Fedora Linux 45",
			model.KindText,
			false,
		},
		{
			"known flag on",
			model.KnownFlag(true),
			"yes",
			model.KindFlag,
			true,
		},
		{
			"known flag off",
			model.KnownFlag(false),
			"no",
			model.KindFlag,
			false,
		},
		{
			"unknown",
			model.Unknown("read failed"),
			"",
			model.KindText,
			false,
		},
		{
			"unavailable",
			model.Unavailable("no source"),
			"",
			model.KindText,
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value.Text != tt.wantText {
				t.Errorf("Text = %q, want %q", tt.value.Text, tt.wantText)
			}
			if tt.value.Kind != tt.wantKind {
				t.Errorf("Kind = %v, want %v", tt.value.Kind, tt.wantKind)
			}
			if got := tt.value.FlagOn(); got != tt.wantFlag {
				t.Errorf("FlagOn() = %v, want %v", got, tt.wantFlag)
			}
		})
	}
}

func TestUnknownAndUnavailableCarryDetail(t *testing.T) {
	if got := model.Unknown("boom").Detail; got != "boom" {
		t.Errorf("Unknown detail = %q", got)
	}
	if got := model.Unavailable("windows").Detail; got != "windows" {
		t.Errorf("Unavailable detail = %q", got)
	}
}

func TestKnownClearsDetail(t *testing.T) {
	v := model.Known("value")
	if v.Detail != "" {
		t.Fatalf("known value kept detail %q", v.Detail)
	}
}

func TestFailMarksUnknownAndKeepsDetail(t *testing.T) {
	v := model.Known("stale")
	v.Fail(errors.New("read failed"))

	if v.State != model.StateUnknown {
		t.Errorf("state = %v, want unknown", v.State)
	}
	if v.Detail != "read failed" {
		t.Errorf("detail = %q", v.Detail)
	}
	if v.Text != "stale" {
		t.Errorf("text = %q, want the previous text kept", v.Text)
	}
}

func TestFailWithNilError(t *testing.T) {
	v := model.Value{}
	v.Fail(nil)

	if v.State != model.StateUnknown {
		t.Errorf("state = %v, want unknown", v.State)
	}
	if v.Detail != "" {
		t.Errorf("detail = %q, want empty", v.Detail)
	}
}
