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

package diagnostics

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"

	"github.com/refansa/whatchamacallit/internal/config"
	"github.com/refansa/whatchamacallit/internal/model"
	"github.com/refansa/whatchamacallit/internal/privilege"
	"github.com/refansa/whatchamacallit/internal/version"
	"github.com/refansa/whatchamacallit/pkg/pci"
)

const (
	programName      = "whatchamacallit"
	probePCI         = "pci.ids"
	probeHwmon       = "hwmon"
	probeGLX         = "glxinfo"
	probeVulkan      = "vulkaninfo"
	probeOpenCL      = "clinfo"
	probeNvidia      = "nvidia-smi"
	probeHelper      = "privhelper"
	probeHelperDMI   = "privhelper-dmi"
	systemTab        = "System"
	hostnameLabel    = "Hostname"
	scrubbedHostname = "sensitive data"
	scrubbedDetail   = "hostname scrubbed for sharing"
	indentTab        = ""
	indentFrame      = "  "
	indentLabel      = "    "
)

type Probe struct {
	Name    string
	Found   bool
	Detail  string
	Summary string
}

func Probes() []Probe {
	info, namesErr := pci.Active()
	pciProbe := Probe{
		Name:   probePCI,
		Found:  namesErr == nil,
		Detail: errorText(namesErr),
	}
	if pciProbe.Found {
		pciProbe.Detail = ""
		pciProbe.Summary = info.Summary()
	}
	helper, helperErr := helperProbe()
	helperDMI := Probe{
		Name:   probeHelperDMI,
		Found:  helper.Found,
		Detail: helper.Detail,
	}
	if helper.Found {
		helperDMI.Detail = "read-dmi verb"
	} else {
		helperDMI.Detail = errorText(helperErr)
	}
	return []Probe{
		pciProbe,
		hwmonProbe(),
		toolProbe(probeGLX),
		toolProbe(probeVulkan),
		toolProbe(probeOpenCL),
		toolProbe(probeNvidia),
		helper,
		helperDMI,
	}
}

func Banner() string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s %s\n", programName, version.Version())
	fmt.Fprintf(&out, "go %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	for _, probe := range Probes() {
		if probe.Summary != "" {
			fmt.Fprintf(&out, "%s %s\n", probe.Name, probe.Summary)
			continue
		}
		if probe.Found {
			fmt.Fprintf(&out, "%s found\n", probe.Name)
			continue
		}
		fmt.Fprintf(&out, "%s absent: %s\n", probe.Name, probe.Detail)
	}
	return out.String()
}

func Document(cfg *config.Config, data *model.Data) string {
	var out strings.Builder
	fmt.Fprintf(&out, "%s issue\n\n", programName)
	out.WriteString(Banner())
	out.WriteString("\nconfig:\n")
	encoded, err := json.MarshalIndent(cfg, indentTab, indentFrame)
	if err != nil {
		fmt.Fprintf(&out, "%s marshal error: %s\n", indentFrame, err)
	} else {
		out.Write(encoded)
		out.WriteString("\n")
	}
	out.WriteString("\nhidden:\n")
	for _, reason := range hiddenReasons(cfg, data) {
		fmt.Fprintf(&out, "%s%s\n", indentFrame, reason)
	}
	for _, tab := range data.Tabs {
		fmt.Fprintf(&out, "\n%s\n", tab.Name)
		for _, frame := range tab.Frames {
			fmt.Fprintf(&out, "%s%s\n", indentFrame, frame.Name)
			for _, label := range frame.Labels {
				text := label.Value.Text
				detail := label.Value.Detail
				if tab.Name == systemTab && label.Name == hostnameLabel {
					text = scrubbedHostname
					detail = scrubbedDetail
				}
				line := fmt.Sprintf("%s%s: %s [%s]", indentLabel, label.Name, text, label.Value.State)
				if detail != "" {
					line += " detail=" + detail
				}
				fmt.Fprintf(&out, "%s\n", line)
			}
		}
	}
	return out.String()
}

func hiddenReasons(cfg *config.Config, data *model.Data) []string {
	reasons := make([]string, 0, len(cfg.Disabled)+1)
	subsystems := make([]string, 0, len(cfg.Disabled))
	for name, disabled := range cfg.Disabled {
		if disabled {
			subsystems = append(subsystems, name)
		}
	}
	sort.Strings(subsystems)
	for _, name := range subsystems {
		reasons = append(reasons, "source "+name+" disabled")
	}
	for _, tab := range data.Tabs {
		if cfg.HideEmptyGraphics && tab.Name == "Graphics" && len(tab.Frames) == 0 {
			reasons = append(reasons, "tab Graphics hidden because no adapter was found")
		}
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "none")
	}
	return reasons
}

func helperProbe() (Probe, error) {
	path, err := privilege.HelperPath()
	if err != nil {
		return Probe{
			Name:   probeHelper,
			Detail: err.Error(),
		}, err
	}
	if _, statErr := os.Stat(path); statErr != nil {
		return Probe{
			Name:   probeHelper,
			Detail: statErr.Error(),
		}, statErr
	}
	return Probe{
		Name:   probeHelper,
		Found:  true,
		Detail: path,
	}, nil
}

func toolProbe(name string) Probe {
	path, err := exec.LookPath(name)
	if err != nil {
		return Probe{
			Name:   name,
			Detail: errorText(err),
		}
	}
	return Probe{
		Name:   name,
		Found:  true,
		Detail: path,
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
