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

package testutil_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/refansa/whatchamacallit/internal/collect"
	"github.com/refansa/whatchamacallit/internal/model"
)

const (
	knownPath       = "../testdata/expected-known.txt"
	scopeAlways     = "always"
	scopeHardware   = "hardware"
	fieldSeparator  = "|"
	tableFieldCount = 4
)

type knownField struct {
	tab   string
	frame string
	label string
	scope string
}

func readKnownFields(t *testing.T) []knownField {
	t.Helper()

	content, err := os.ReadFile(knownPath)
	if err != nil {
		t.Fatalf("read expected-known: %v", err)
	}
	fields := make([]knownField, 0, 16)
	for number, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.Split(line, fieldSeparator)
		if len(parts) != tableFieldCount {
			t.Fatalf("line %d: %d fields, want %d", number+1, len(parts), tableFieldCount)
		}
		scope := parts[3]
		if scope != scopeAlways && scope != scopeHardware {
			t.Fatalf("line %d: unknown scope %q", number+1, scope)
		}
		fields = append(fields, knownField{
			tab:   parts[0],
			frame: parts[1],
			label: parts[2],
			scope: scope,
		})
	}
	return fields
}

func TestExpectedKnownNamesFields(t *testing.T) {
	data := &model.Data{}
	collectors := []model.Collector{
		collect.NewSystem(),
		collect.NewCPU(),
		collect.NewAbout(),
	}
	for _, err := range model.Run(context.Background(), data, collectors) {
		t.Logf("collector error: %v", err)
	}

	for _, field := range readKnownFields(t) {
		value, found := lookup(data, field)
		if !found {
			t.Errorf("%s|%s|%s is listed but no collector emits it", field.tab, field.frame, field.label)
			continue
		}
		if field.scope == scopeAlways && value.State != model.StateKnown {
			t.Errorf("%s|%s|%s is %q but the table says always known", field.tab, field.frame, field.label, value.State)
		}
	}
}

func TestExpectedKnownRejectsUnknownField(t *testing.T) {
	data := &model.Data{}
	_, found := lookup(data, knownField{
		tab:   "CPU",
		frame: "Processor",
		label: "Not A Real Label",
	})
	if found {
		t.Fatal("lookup invented a field")
	}
}

func lookup(data *model.Data, field knownField) (model.Value, bool) {
	for _, tab := range data.Tabs {
		if tab.Name != field.tab {
			continue
		}
		for _, frame := range tab.Frames {
			if frame.Name != field.frame {
				continue
			}
			for _, label := range frame.Labels {
				if label.Name == field.label {
					return label.Value, true
				}
			}
		}
	}
	return model.Value{}, false
}

func TestFixturesAreReferenced(t *testing.T) {
	root := repositoryRoot(t)
	directories, err := fixtureDirectories(root)
	if err != nil {
		t.Fatalf("walk fixtures: %v", err)
	}
	if len(directories) == 0 {
		t.Fatal("no testdata directories found")
	}
	for _, directory := range directories {
		references := referenceSources(t, directory)
		files, err := os.ReadDir(directory)
		if err != nil {
			t.Fatalf("read %s: %v", directory, err)
		}
		for _, file := range files {
			if file.IsDir() || file.Name() == "README.md" {
				continue
			}
			if !strings.Contains(references, file.Name()) {
				t.Errorf("%s is not referenced by a test", filepath.Join(directory, file.Name()))
			}
		}
	}
}

func referenceSources(t *testing.T, directory string) string {
	t.Helper()

	var builder strings.Builder
	packageDir := filepath.Dir(directory)
	if strings.HasPrefix(packageDir, repositoryRoot(t)+string(filepath.Separator)+"internal") && filepath.Base(directory) == "testdata" && filepath.Base(packageDir) == "internal" {
		return sharedReferences(t, repositoryRoot(t))
	}
	entries, err := os.ReadDir(packageDir)
	if err != nil {
		t.Fatalf("read %s: %v", packageDir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		content, err := os.ReadFile(filepath.Join(packageDir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		builder.Write(content)
	}
	manifests, err := filepath.Glob(filepath.Join(directory, "*.json"))
	if err != nil {
		t.Fatalf("glob manifests: %v", err)
	}
	for _, manifest := range manifests {
		content, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatalf("read %s: %v", manifest, err)
		}
		builder.Write(content)
	}
	return builder.String()
}

func sharedReferences(t *testing.T, root string) string {
	t.Helper()

	var builder strings.Builder
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if strings.HasPrefix(entry.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		builder.Write(content)
		return nil
	})
	if err != nil {
		t.Fatalf("walk shared fixtures: %v", err)
	}
	return builder.String()
}

func fixtureDirectories(root string) ([]string, error) {
	directories := make([]string, 0, 8)
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") && path != root {
			return filepath.SkipDir
		}
		if name == "testdata" {
			directories = append(directories, path)
			return filepath.SkipDir
		}
		return nil
	})
	return directories, err
}

func repositoryRoot(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}
