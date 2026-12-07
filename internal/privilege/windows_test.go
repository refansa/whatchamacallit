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

//go:build windows

package privilege_test

import (
	"testing"

	"github.com/refansa/whatchamacallit/internal/privilege"
)

func TestWindowsClientIsUnavailable(t *testing.T) {
	client := privilege.NewClient()

	if client.Available() {
		t.Error("client should be unavailable on windows")
	}
	if _, err := client.ReadMSR(0, 0); err != privilege.ErrUnsupported {
		t.Errorf("ReadMSR err = %v", err)
	}
	if _, err := client.ReadPCI(0, 0, 0, 0, 4); err != privilege.ErrUnsupported {
		t.Errorf("ReadPCI err = %v", err)
	}
	if _, err := client.ReadSMBus(0, 0, 0, 1); err != privilege.ErrUnsupported {
		t.Errorf("ReadSMBus err = %v", err)
	}
	if err := client.LoadModule("msr"); err != privilege.ErrUnsupported {
		t.Errorf("LoadModule err = %v", err)
	}
	if err := privilege.Launch("helper.exe"); err != privilege.ErrUnsupported {
		t.Errorf("Launch err = %v", err)
	}
}
