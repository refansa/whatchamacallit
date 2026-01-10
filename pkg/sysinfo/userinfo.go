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

package sysinfo

import (
	"os/user"
	"runtime"
	"strings"
)

// UserInfo holds the login user information.
type UserInfo struct {
	UserName      string
	DisplayName   string
	UserID        string
	GroupID       string
	HomeDirectory string
}

// GetUserInfo retrieves the current user information.
func GetUserInfo() (*UserInfo, error) {
	currentUser, err := user.Current()
	if err != nil {
		return nil, err
	}

	userInfo := &UserInfo{
		UserName:      currentUser.Username,
		DisplayName:   currentUser.Name,
		UserID:        currentUser.Uid,
		GroupID:       currentUser.Gid,
		HomeDirectory: currentUser.HomeDir,
	}

	// If on Windows, strip the "HOSTNAME\" prefix.
	if runtime.GOOS == "windows" {
		if parts := strings.Split(userInfo.UserName, "\\"); len(parts) > 1 {
			userInfo.UserName = parts[1]
		}
	}

	return userInfo, nil
}
