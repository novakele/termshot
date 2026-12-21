// Copyright © 2025 The Homeport Team
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
// THE SOFTWARE.

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/pflag"

	"github.com/homeport/termshot/internal/config"
)

// newFlags builds a flag set that mirrors the subset of termshot flags the
// config can drive, with the same built-in defaults.
func newFlags() *pflag.FlagSet {
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.Int("columns", 0, "")
	fs.Bool("fit-width", false, "")
	fs.Int("margin", 48, "")
	fs.Int("padding", 24, "")
	fs.Bool("no-shadow", false, "")
	fs.String("label", "", "")
	fs.String("filename", "{command}_%Y-%m-%d_%H-%M-%S.png", "")
	return fs
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestConfigAppliesToUnsetFlags(t *testing.T) {
	path := writeConfig(t, "columns: 120\nmargin: 10\nno-shadow: true\nlabel: \"$ \"\nfilename: shot.png\n")

	cfg, warnings, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	fs := newFlags()
	if err := cfg.ApplyTo(fs); err != nil {
		t.Fatalf("ApplyTo: %v", err)
	}

	if got, _ := fs.GetInt("columns"); got != 120 {
		t.Errorf("columns = %d, want 120", got)
	}
	if got, _ := fs.GetInt("margin"); got != 10 {
		t.Errorf("margin = %d, want 10", got)
	}
	if got, _ := fs.GetBool("no-shadow"); got != true {
		t.Errorf("no-shadow = %v, want true", got)
	}
	if got, _ := fs.GetString("filename"); got != "shot.png" {
		t.Errorf("filename = %q, want shot.png", got)
	}
	if got, _ := fs.GetString("label"); got != "$ " {
		t.Errorf("label = %q, want %q", got, "$ ")
	}
	// padding not in file: keeps its built-in default
	if got, _ := fs.GetInt("padding"); got != 24 {
		t.Errorf("padding = %d, want default 24", got)
	}
}

func TestExplicitFlagWinsOverConfig(t *testing.T) {
	path := writeConfig(t, "columns: 120\n")

	cfg, _, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	fs := newFlags()
	// Simulate the user passing --columns 80 on the command line.
	if err := fs.Set("columns", "80"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := cfg.ApplyTo(fs); err != nil {
		t.Fatalf("ApplyTo: %v", err)
	}

	if got, _ := fs.GetInt("columns"); got != 80 {
		t.Errorf("columns = %d, want 80 (explicit flag must win)", got)
	}
}

func TestUnknownFlagInConfigIsSkipped(t *testing.T) {
	// "theme" is a known config key but may not exist as a flag in this build.
	path := writeConfig(t, "theme: light\ncolumns: 100\n")

	cfg, _, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	fs := newFlags() // has no "theme" flag
	if err := cfg.ApplyTo(fs); err != nil {
		t.Fatalf("ApplyTo should ignore missing flags, got: %v", err)
	}
	if got, _ := fs.GetInt("columns"); got != 100 {
		t.Errorf("columns = %d, want 100", got)
	}
}

func TestUnknownKeyProducesWarning(t *testing.T) {
	path := writeConfig(t, "colums: 120\n") // typo: "colums"

	_, warnings, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(warnings) != 1 || warnings[0] != "colums" {
		t.Errorf("warnings = %v, want [colums]", warnings)
	}
}

func TestMissingFileIsNotExist(t *testing.T) {
	_, _, err := config.Load(filepath.Join(t.TempDir(), "does-not-exist.yaml"))
	if err == nil || !os.IsNotExist(err) {
		t.Errorf("err = %v, want an os.IsNotExist error", err)
	}
}

func TestCreateWritesTemplateWhenMissing(t *testing.T) {
	// A nested, not-yet-existing directory: Create must make it.
	path := filepath.Join(t.TempDir(), "termshot", "config.yaml")

	created, err := config.Create(path)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if !created {
		t.Fatal("created = false, want true for a missing file")
	}

	// The template must be valid YAML with no active or unknown keys, so a
	// fresh file changes nothing and stays in sync with the known keys.
	cfg, warnings, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load of created file: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("unexpected warnings from template: %v", warnings)
	}
	if *cfg != (config.Config{}) {
		t.Errorf("template set a value, want all-empty config: %+v", cfg)
	}
}

func TestCreateDoesNotOverwrite(t *testing.T) {
	path := writeConfig(t, "columns: 99\n")

	created, err := config.Create(path)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created {
		t.Error("created = true, want false for an existing file")
	}

	data, err := os.ReadFile(path) //nolint:gosec // path is a test temp file we just wrote
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "columns: 99\n" {
		t.Errorf("file was modified: %q", data)
	}
}

func TestMalformedYAMLErrors(t *testing.T) {
	path := writeConfig(t, "columns: : : not valid\n")
	if _, _, err := config.Load(path); err == nil {
		t.Error("expected an error for malformed YAML, got nil")
	}
}
