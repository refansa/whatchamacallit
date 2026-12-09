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

package privilege

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

var ErrLaunchTimeout = errors.New("privileged helper did not start")

const launchPoll = 100 * time.Millisecond

func Ensure(helperPath string, timeout time.Duration) error {
	return ensure(helperPath, socketPath(), Launch, func() bool {
		return NewClient().Available()
	}, timeout)
}

func HelperPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(executable), "wha-helper"), nil
}

func ensure(helperPath, socket string, launch func(string, string) error, ready func() bool, timeout time.Duration) error {
	if ready() {
		return nil
	}
	if err := launch(helperPath, socket); err != nil {
		return err
	}
	deadline := time.Now().Add(timeout)
	for {
		if ready() {
			return nil
		}
		if !time.Now().Before(deadline) {
			return ErrLaunchTimeout
		}
		time.Sleep(launchPoll)
	}
}
