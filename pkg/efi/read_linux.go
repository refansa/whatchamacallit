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

package efi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

const (
	readvarTool     = "efi-readvar"
	readvarVariable = "-v"
	platformKey     = "PK"
	readTimeout     = 2 * time.Second
)

type Runner struct {
	Run     func(ctx context.Context, name string, args ...string) ([]byte, error)
	Timeout time.Duration
}

func DefaultRunner() Runner {
	return Runner{
		Run:     runReadvar,
		Timeout: readTimeout,
	}
}

func (r Runner) Key(parent context.Context) (Key, error) {
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = readTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	output, err := r.Run(ctx, readvarTool, readvarVariable, platformKey)
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return Key{}, ErrToolUnavailable
		}
		return Key{}, fmt.Errorf("efi-readvar: %w", err)
	}
	return Parse(bytes.NewReader(output))
}

func Read(ctx context.Context) (Key, error) {
	return DefaultRunner().Key(ctx)
}

func runReadvar(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}
