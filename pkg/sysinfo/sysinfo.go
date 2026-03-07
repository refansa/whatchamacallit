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

// sysinfo provides operating system information.
//
// The implementation detail of retrieving the information varies
// based on the operating system.
package sysinfo

import (
	"os"
	"runtime"
)

// SystemInfo holds basic information about the system.
type SystemInfo struct {
	OSPlatform   string
	OSVersion    string
	Hostname     string
	UserInfo     UserInfo
	IsUEFIBoot   bool
	IsSecureBoot bool
	IsHVCI       bool
}

// GetSystemInfo retrieves basic system information.
func GetSystemInfo() (*SystemInfo, error) {
	osVersion := GetOSVersion()
	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	userInfo, err := GetUserInfo()
	if err != nil {
		return nil, err
	}

	isUEFIBoot := IsUEFIBoot()
	isSecureBoot := IsSecureBoot()
	isHVCI := IsHVCI()

	info := &SystemInfo{
		OSPlatform:   runtime.GOOS,
		OSVersion:    osVersion,
		Hostname:     hostname,
		UserInfo:     *userInfo,
		IsUEFIBoot:   isUEFIBoot,
		IsSecureBoot: isSecureBoot,
		IsHVCI:       isHVCI,
	}

	return info, nil
}
