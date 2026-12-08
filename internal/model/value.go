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

package model

const (
	yesText = "yes"
	noText  = "no"
)

type Value struct {
	Text   string
	State  State
	Kind   Kind
	Detail string
}

func Known(text string) Value {
	return Value{
		Text:  text,
		State: StateKnown,
		Kind:  KindText,
	}
}

func KnownFlag(on bool) Value {
	text := noText
	if on {
		text = yesText
	}
	return Value{
		Text:  text,
		State: StateKnown,
		Kind:  KindFlag,
	}
}

func Unknown(detail string) Value {
	return Value{
		State:  StateUnknown,
		Kind:   KindText,
		Detail: detail,
	}
}

func Unavailable(detail string) Value {
	return Value{
		State:  StateUnavailable,
		Kind:   KindText,
		Detail: detail,
	}
}

func (v Value) FlagOn() bool {
	return v.Kind == KindFlag && v.Text == yesText
}
