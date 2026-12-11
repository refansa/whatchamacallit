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

package gpu

// Reference documentation:
// https://registry.khronos.org/OpenGL/
// https://vulkan.lunarg.com/doc/view/latest/linux/vulkaninfo.html
// https://manpages.debian.org/testing/clinfo/clinfo.1.en.html
// https://registry.khronos.org/vulkan/specs/latest/man/html/VK_KHR_ray_tracing_pipeline.html

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	probeTimeout         = 2 * time.Second
	probeToolGL          = "glxinfo"
	probeToolVulkan      = "vulkaninfo"
	probeToolOpenCL      = "clinfo"
	probeArgBrief        = "-B"
	probeArgRaw          = "--raw"
	glVersionPrefix      = "OpenGL version string:"
	glDriverMesa         = "Mesa "
	glDriverNVIDIA       = "NVIDIA "
	vulkanInstancePrefix = "Vulkan Instance Version:"
	vulkanAPIPrefix      = "apiVersion ="
	openCLMarker         = "OpenCL "
	rayTracingExtension  = "VK_KHR_ray_tracing_pipeline"
)

type APIs struct {
	OpenGL       string
	Vulkan       string
	OpenCL       string
	OpenGLDriver string
	RayTracing   bool
	Devices      []Device
}

type Prober struct {
	Run     func(ctx context.Context, name string, args ...string) ([]byte, error)
	Timeout time.Duration
}

var (
	apiOnce  sync.Once
	apiCache APIs
)

func SystemAPIs() APIs {
	apiOnce.Do(func() {
		apiCache = DefaultProber().Probe(context.Background())
	})
	return apiCache
}

func DefaultProber() Prober {
	return Prober{
		Run:     runProbe,
		Timeout: probeTimeout,
	}
}

func (p Prober) Probe(parent context.Context) APIs {
	glxinfo := p.query(parent, probeToolGL, probeArgBrief)
	vulkaninfo := p.query(parent, probeToolVulkan)
	clinfo := p.query(parent, probeToolOpenCL, probeArgRaw)
	return APIs{
		OpenGL:       parseOpenGLVersion(glxinfo),
		Vulkan:       parseVulkanVersion(vulkaninfo),
		OpenCL:       parseOpenCLVersion(clinfo),
		OpenGLDriver: parseOpenGLDriver(glxinfo),
		RayTracing:   strings.Contains(string(vulkaninfo), rayTracingExtension),
		Devices:      mergeDevices(parseVulkanDevices(vulkaninfo), parseOpenCLDevices(clinfo)),
	}
}

func (p Prober) query(parent context.Context, name string, args ...string) []byte {
	timeout := p.Timeout
	if timeout <= 0 {
		timeout = probeTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	output, err := p.Run(ctx, name, args...)
	if err != nil {
		return nil
	}
	return output
}

func runProbe(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}

func parseOpenGLVersion(output []byte) string {
	for _, line := range strings.Split(string(output), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, glVersionPrefix) {
			continue
		}
		fields := strings.Fields(strings.TrimPrefix(trimmed, glVersionPrefix))
		if len(fields) == 0 {
			return ""
		}
		return fields[0]
	}
	return ""
}

func parseOpenGLDriver(output []byte) string {
	for _, line := range strings.Split(string(output), "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, glVersionPrefix) {
			continue
		}
		rest := strings.TrimPrefix(trimmed, glVersionPrefix)
		for _, marker := range []string{
			glDriverMesa,
			glDriverNVIDIA,
		} {
			index := strings.Index(rest, marker)
			if index < 0 {
				continue
			}
			fields := strings.Fields(rest[index+len(marker):])
			if len(fields) == 0 {
				return ""
			}
			return fields[0]
		}
		return ""
	}
	return ""
}

func parseVulkanVersion(output []byte) string {
	text := string(output)
	if index := strings.Index(text, vulkanInstancePrefix); index >= 0 {
		line := text[index+len(vulkanInstancePrefix):]
		if end := strings.IndexByte(line, '\n'); end >= 0 {
			line = line[:end]
		}
		return strings.TrimSpace(line)
	}
	if index := strings.Index(text, vulkanAPIPrefix); index >= 0 {
		line := text[index+len(vulkanAPIPrefix):]
		fields := strings.Fields(line)
		if len(fields) == 0 {
			return ""
		}
		return fields[0]
	}
	return ""
}

func parseOpenCLVersion(output []byte) string {
	text := string(output)
	index := strings.Index(text, openCLMarker)
	if index < 0 {
		return ""
	}
	fields := strings.Fields(text[index+len(openCLMarker):])
	if len(fields) == 0 {
		return ""
	}
	return fields[0]
}
