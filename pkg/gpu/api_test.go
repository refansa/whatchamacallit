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

import (
	"context"
	"errors"
	"testing"
)

func TestParseOpenGLVersion(t *testing.T) {
	output := []byte(`name of display: :0
OpenGL vendor string: Intel
OpenGL renderer string: Mesa Intel(R) UHD Graphics 620
OpenGL core profile version string: 4.6 (Core Profile) Mesa 24.0.0
OpenGL version string: 4.6 (Compatibility Profile) Mesa 24.0.0
`)
	if got := parseOpenGLVersion(output); got != "4.6" {
		t.Errorf("version = %q, want 4.6", got)
	}
	if got := parseOpenGLVersion(nil); got != "" {
		t.Errorf("empty output = %q", got)
	}
}

func TestParseVulkanVersion(t *testing.T) {
	instance := []byte("==========\nVulkan Instance Version: 1.3.275\n\nInstance Extensions: count = 24\n")
	if got := parseVulkanVersion(instance); got != "1.3.275" {
		t.Errorf("version = %q, want 1.3.275", got)
	}

	summary := []byte("apiVersion = 1.3.280 (4202823)\n")
	if got := parseVulkanVersion(summary); got != "1.3.280" {
		t.Errorf("version = %q, want 1.3.280", got)
	}
}

func TestParseOpenCLVersion(t *testing.T) {
	output := []byte("Platform Name                                   Intel\nPlatform Version: OpenCL 3.0 \n")
	if got := parseOpenCLVersion(output); got != "3.0" {
		t.Errorf("version = %q, want 3.0", got)
	}
}

type probeRecorder struct {
	outputs map[string][]byte
	calls   []string
}

func (p *probeRecorder) run(_ context.Context, name string, _ ...string) ([]byte, error) {
	p.calls = append(p.calls, name)
	output, ok := p.outputs[name]
	if !ok {
		return nil, errors.New("not installed")
	}
	return output, nil
}

func TestProberProbe(t *testing.T) {
	recorder := &probeRecorder{
		outputs: map[string][]byte{
			probeToolGL:     []byte("OpenGL version string: 4.6 (Compatibility Profile) Mesa 24.0.0\n"),
			probeToolVulkan: []byte("Vulkan Instance Version: 1.3.275\nVK_KHR_ray_tracing_pipeline\n"),
			probeToolOpenCL: []byte("Platform Version: OpenCL 3.0\n"),
		},
	}
	prober := Prober{
		Run: recorder.run,
	}
	apis := prober.Probe(context.Background())
	if apis.OpenGL != "4.6" || apis.Vulkan != "1.3.275" || apis.OpenCL != "3.0" {
		t.Errorf("apis = %+v", apis)
	}
	if !apis.RayTracing {
		t.Error("ray tracing extension was not detected")
	}
	if len(recorder.calls) != 3 {
		t.Errorf("calls = %v", recorder.calls)
	}
}

func TestProberProbeWithoutTools(t *testing.T) {
	recorder := &probeRecorder{
		outputs: map[string][]byte{},
	}
	apis := Prober{
		Run: recorder.run,
	}.Probe(context.Background())
	if apis.OpenGL != "" || apis.Vulkan != "" || apis.OpenCL != "" || apis.RayTracing {
		t.Errorf("apis = %+v", apis)
	}
}
