// Copyright © 2026 The Homeport Team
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

//go:build unix && !darwin

package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/homeport/termshot/internal/img"
)

// stub writes an executable shell script named tool into dir that records its
// arguments and stdin, so clipboard tool invocation can be tested without a
// real display.
func stub(t *testing.T, dir, tool string) {
	t.Helper()
	// Give the script its own PATH for cat/printf: the test narrows the
	// process PATH to just this dir so LookPath finds only the stubs.
	script := "#!/bin/sh\nPATH=/usr/bin:/bin:/usr/local/bin\nprintf '%s' \"$*\" > \"" + dir + "/" + tool + ".args\"\ncat > \"" + dir + "/" + tool + ".stdin\"\n"
	if err := os.WriteFile(filepath.Join(dir, tool), []byte(script), 0o755); err != nil { //nolint:gosec // test stub must be executable
		t.Fatalf("write stub %s: %v", tool, err)
	}
}

func TestClipboardCommandSelection(t *testing.T) {
	dir := t.TempDir()
	stub(t, dir, "wl-copy")
	stub(t, dir, "xclip")
	t.Setenv("PATH", dir)

	t.Run("wayland prefers wl-copy", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "wayland-0")
		t.Setenv("DISPLAY", ":0")
		name, args, ok := clipboardCommand()
		if !ok || filepath.Base(name) != "wl-copy" {
			t.Fatalf("got %q ok=%v, want wl-copy", name, ok)
		}
		if strings.Join(args, " ") != "--type image/png" {
			t.Errorf("wl-copy args = %v", args)
		}
	})

	t.Run("x11 uses xclip", func(t *testing.T) {
		t.Setenv("WAYLAND_DISPLAY", "")
		t.Setenv("DISPLAY", ":0")
		name, _, ok := clipboardCommand()
		if !ok || filepath.Base(name) != "xclip" {
			t.Fatalf("got %q ok=%v, want xclip", name, ok)
		}
	})
}

func TestClipboardCommandFallsBackToInstalledTool(t *testing.T) {
	t.Run("wayland session, only xclip installed", func(t *testing.T) {
		dir := t.TempDir()
		stub(t, dir, "xclip")
		t.Setenv("PATH", dir)
		t.Setenv("WAYLAND_DISPLAY", "wayland-0")
		t.Setenv("DISPLAY", "")
		name, _, ok := clipboardCommand()
		if !ok || filepath.Base(name) != "xclip" {
			t.Fatalf("got %q ok=%v, want fallback to xclip", name, ok)
		}
	})

	t.Run("x11 session, only wl-copy installed", func(t *testing.T) {
		dir := t.TempDir()
		stub(t, dir, "wl-copy")
		t.Setenv("PATH", dir)
		t.Setenv("WAYLAND_DISPLAY", "")
		t.Setenv("DISPLAY", ":0")
		name, _, ok := clipboardCommand()
		if !ok || filepath.Base(name) != "wl-copy" {
			t.Fatalf("got %q ok=%v, want fallback to wl-copy", name, ok)
		}
	})
}

func TestClipboardCommandNoneInstalled(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // empty dir
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	t.Setenv("DISPLAY", ":0")
	if _, _, ok := clipboardCommand(); ok {
		t.Fatal("ok = true, want false when no tool is installed")
	}
}

// TestCopyToClipboardPipesPNG checks the full copyToClipboard path for both
// tools: the chosen tool is invoked with an image/png target and receives a
// real PNG on stdin.
func TestCopyToClipboardPipesPNG(t *testing.T) {
	cases := []struct {
		tool    string
		wayland string
		display string
	}{
		{"xclip", "", ":0"},
		{"wl-copy", "wayland-0", ""},
	}

	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			dir := t.TempDir()
			stub(t, dir, tc.tool)
			t.Setenv("PATH", dir)
			t.Setenv("WAYLAND_DISPLAY", tc.wayland)
			t.Setenv("DISPLAY", tc.display)

			scaffold := img.NewImageCreator()
			if err := scaffold.AddContent(strings.NewReader("hello")); err != nil {
				t.Fatal(err)
			}
			if err := copyToClipboard(scaffold); err != nil {
				t.Fatalf("copyToClipboard: %v", err)
			}

			got, err := os.ReadFile(filepath.Join(dir, tc.tool+".stdin")) //nolint:gosec // test temp path
			if err != nil {
				t.Fatalf("read captured stdin: %v", err)
			}
			if !bytes.HasPrefix(got, []byte("\x89PNG\r\n\x1a\n")) {
				t.Errorf("clipboard stdin is not a PNG (first bytes %x)", got[:min(8, len(got))])
			}

			args, err := os.ReadFile(filepath.Join(dir, tc.tool+".args")) //nolint:gosec // test temp path
			if err != nil {
				t.Fatalf("read captured args: %v", err)
			}
			if !strings.Contains(string(args), "image/png") {
				t.Errorf("%s not told image/png: %q", tc.tool, args)
			}
		})
	}
}

func TestCopyToClipboardErrorsWithoutTool(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	t.Setenv("DISPLAY", ":0")

	scaffold := img.NewImageCreator()
	if err := scaffold.AddContent(strings.NewReader("hi")); err != nil {
		t.Fatal(err)
	}
	err := copyToClipboard(scaffold)
	if err == nil || !strings.Contains(err.Error(), "no clipboard tool") {
		t.Fatalf("err = %v, want a 'no clipboard tool' error", err)
	}
}
