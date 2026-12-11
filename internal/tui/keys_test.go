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

package tui

import (
	"errors"
	"testing"
	"time"

	"github.com/refansa/whatchamacallit/internal/model"
)

func TestResolveKeymap(t *testing.T) {
	names := []string{
		keymapArrows,
		keymapEmacs,
		keymapInvert,
		keymapVim,
	}
	for _, name := range names {
		if _, err := resolveKeymap(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
	}
	if _, err := resolveKeymap("bogus"); !errors.Is(err, ErrKeymap) {
		t.Fatalf("err = %v", err)
	}
}

func TestKeymapNavigation(t *testing.T) {
	if got := keymaps[keymapArrows].Left.Keys()[0]; got != "left" {
		t.Fatalf("arrows left = %q", got)
	}
	if got := keymaps[keymapEmacs].Left.Keys()[0]; got != "ctrl+b" {
		t.Fatalf("emacs left = %q", got)
	}
	if got := keymaps[keymapInvert].Left.Keys()[0]; got != "j" {
		t.Fatalf("inverted-t left = %q", got)
	}
	if got := keymaps[keymapVim].Left.Keys()[0]; got != "h" {
		t.Fatalf("vim left = %q", got)
	}
	if got := keymaps[keymapVim].Up.Keys()[0]; got != "k" {
		t.Fatalf("vim up = %q", got)
	}
	if got := keymaps[keymapInvert].Up.Keys()[0]; got != "i" {
		t.Fatalf("inverted-t up = %q", got)
	}
}

func TestKeymapSharedBindings(t *testing.T) {
	for name, mapping := range keymaps {
		if got := mapping.Toggle.Keys()[0]; got != "enter" {
			t.Errorf("%s toggle = %q", name, got)
		}
		if got := mapping.Mode.Keys()[0]; got != "m" {
			t.Errorf("%s mode = %q", name, got)
		}
		if got := mapping.Test.Keys()[0]; got != "t" {
			t.Errorf("%s test = %q", name, got)
		}
		if got := len(mapping.Quit.Keys()); got != 3 {
			t.Errorf("%s quit keys = %d", name, got)
		}
	}
}

func TestBindingLabels(t *testing.T) {
	if got := bindingLabel(keymaps[keymapArrows].Left); got != "Left" {
		t.Fatalf("arrow left label = %q", got)
	}
	if got := bindingLabel(keymaps[keymapEmacs].Left); got != "Ctrl-B" {
		t.Fatalf("emacs left label = %q", got)
	}
	if got := bindingLabel(keymaps[keymapVim].Help); got != "?" {
		t.Fatalf("vim help label = %q", got)
	}
	if got := bindingLabel(keymaps[keymapVim].Quit); got != "q" {
		t.Fatalf("vim quit label = %q", got)
	}
}

func TestEveryTabReachable(t *testing.T) {
	want := []string{
		"CPU",
		"Caches",
		"Motherboard",
		"Memory",
		"System",
		"Graphics",
		"Bench",
		"About",
		"User",
	}
	names := []string{
		keymapArrows,
		keymapEmacs,
		keymapInvert,
		keymapVim,
	}
	for _, keymapName := range names {
		m, err := New(parityData(), nil, model.Selection{}, keymapName, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		m.SetTab("CPU")
		for index, name := range want {
			if got := m.currentTab().Name; got != name {
				t.Fatalf("%s tab %d = %q, want %q", keymapName, index, got, name)
			}
			if index+1 < len(want) {
				_, _ = m.Update(messageForBinding(m.keys.Right.Keys()[0]))
			}
		}
	}
}
