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

// Package config loads user default flag values for termshot from a YAML
// file, so that frequently used flags do not need to be typed on every run.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/spf13/pflag"
	yaml "go.yaml.in/yaml/v3"
)

// EnvVar is the environment variable that can point at a config file,
// taking precedence over the default per-user location.
const EnvVar = "TERMSHOT_CONFIG"

// Config holds the user default values. Every field is a pointer so that a
// value left out of the file can be told apart from an explicit zero value.
// The yaml keys deliberately mirror the command-line flag names.
type Config struct {
	Columns      *int    `yaml:"columns"`
	FitWidth     *bool   `yaml:"fit-width"`
	Margin       *int    `yaml:"margin"`
	Padding      *int    `yaml:"padding"`
	ShowCmd      *bool   `yaml:"show-cmd"`
	NoDecoration *bool   `yaml:"no-decoration"`
	NoShadow     *bool   `yaml:"no-shadow"`
	ClipCanvas   *bool   `yaml:"clip-canvas"`
	Label        *string `yaml:"label"`
	Filename     *string `yaml:"filename"`
	Theme        *string `yaml:"theme"`
}

// knownKeys lists every recognised yaml key, used to warn about typos.
var knownKeys = map[string]struct{}{
	"columns": {}, "fit-width": {}, "margin": {}, "padding": {},
	"show-cmd": {}, "no-decoration": {}, "no-shadow": {}, "clip-canvas": {},
	"label": {}, "filename": {}, "theme": {},
}

// DefaultPath returns the config file location to use when none is given on
// the command line: the TERMSHOT_CONFIG environment variable if set,
// otherwise <user-config-dir>/termshot/config.yaml. The returned path is not
// guaranteed to exist.
func DefaultPath() (string, error) {
	if p := os.Getenv(EnvVar); p != "" {
		return p, nil
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "termshot", "config.yaml"), nil
}

// Load reads and parses the config file at path. It returns the parsed
// Config, a list of non-fatal warnings (for example about unknown keys), and
// an error only when the file cannot be read or is not valid YAML. A missing
// file surfaces as an error that satisfies os.IsNotExist, so callers can
// decide whether that is fatal.
func Load(path string) (*Config, []string, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, nil, fmt.Errorf("failed to parse config file %q: %w", path, err)
	}

	return &cfg, unknownKeys(data), nil
}

// unknownKeys returns a sorted list of top-level keys in the raw document
// that are not recognised, so the user can be warned about likely typos.
func unknownKeys(data []byte) []string {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil
	}

	var unknown []string
	for key := range raw {
		if _, ok := knownKeys[key]; !ok {
			unknown = append(unknown, key)
		}
	}

	sort.Strings(unknown)
	return unknown
}

// ApplyTo sets flag values from the config, but only for flags that exist in
// the set and that the user did not pass explicitly on the command line. This
// keeps the precedence flag > config > built-in default, and lets the config
// mention a flag that a given build may not have yet.
func (c *Config) ApplyTo(flags *pflag.FlagSet) error {
	type entry struct {
		name  string
		value string
		set   bool
	}

	entries := []entry{
		{"columns", intVal(c.Columns), c.Columns != nil},
		{"fit-width", boolVal(c.FitWidth), c.FitWidth != nil},
		{"margin", intVal(c.Margin), c.Margin != nil},
		{"padding", intVal(c.Padding), c.Padding != nil},
		{"show-cmd", boolVal(c.ShowCmd), c.ShowCmd != nil},
		{"no-decoration", boolVal(c.NoDecoration), c.NoDecoration != nil},
		{"no-shadow", boolVal(c.NoShadow), c.NoShadow != nil},
		{"clip-canvas", boolVal(c.ClipCanvas), c.ClipCanvas != nil},
		{"label", strVal(c.Label), c.Label != nil},
		{"filename", strVal(c.Filename), c.Filename != nil},
		{"theme", strVal(c.Theme), c.Theme != nil},
	}

	for _, e := range entries {
		if !e.set {
			continue
		}

		flag := flags.Lookup(e.name)
		if flag == nil || flag.Changed {
			// Flag not present in this build, or set explicitly on the
			// command line: in both cases leave it untouched.
			continue
		}

		if err := flags.Set(e.name, e.value); err != nil {
			return fmt.Errorf("invalid config value for %q: %w", e.name, err)
		}
	}

	return nil
}

func intVal(p *int) string {
	if p == nil {
		return ""
	}
	return strconv.Itoa(*p)
}

func boolVal(p *bool) string {
	if p == nil {
		return ""
	}
	return strconv.FormatBool(*p)
}

func strVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
