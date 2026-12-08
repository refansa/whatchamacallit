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

package collect

import (
	"context"

	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/pkg/sysinfo"
)

type User struct {
	Current func() (*sysinfo.UserInfo, error)
}

func NewUser() User {
	return User{
		Current: sysinfo.GetUserInfo,
	}
}

func (c User) Name() string {
	return "user"
}

func (c User) Fill(ctx context.Context, d *model.Data) error {
	frame := d.Tab("User").Frame("User")
	info, err := c.Current()
	if err != nil {
		for _, name := range userLabels {
			frame.Set(name, failed(err))
		}
		return err
	}

	frame.Set("Username", model.Known(info.UserName))
	frame.Set("Display Name", model.Known(info.DisplayName))
	frame.Set("User ID (UID)", model.Known(info.UserID))
	frame.Set("Group ID (GID)", model.Known(info.GroupID))
	frame.Set("Home Directory", model.Known(info.HomeDirectory))
	return nil
}

var userLabels = []string{
	"Username",
	"Display Name",
	"User ID (UID)",
	"Group ID (GID)",
	"Home Directory",
}
