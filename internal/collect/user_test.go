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

package collect_test

import (
	"context"
	"errors"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

func TestUserFillsEveryLabel(t *testing.T) {
	c := collect.NewUser()
	c.Current = func() (*sysinfo.UserInfo, error) {
		return &sysinfo.UserInfo{
			UserName:      "u",
			DisplayName:   "U",
			UserID:        "1",
			GroupID:       "2",
			HomeDirectory: "/h",
		}, nil
	}

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	if got := len(d.Tab("User").Frame("User").Labels); got != 5 {
		t.Fatalf("labels = %d, want 5", got)
	}
}

func TestUserFailureMarksEveryLabel(t *testing.T) {
	c := collect.NewUser()
	c.Current = func() (*sysinfo.UserInfo, error) { return nil, errors.New("no user") }

	d := &model.Data{}
	if err := c.Fill(context.Background(), d); err == nil {
		t.Fatal("expected an error")
	}

	for _, label := range d.Tab("User").Frame("User").Labels {
		if label.Value.State != model.StateUnknown {
			t.Errorf("%q state = %v, want unknown", label.Name, label.Value.State)
		}
	}
}
