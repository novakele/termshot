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
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	"golang.org/x/term"

	"github.com/homeport/termshot/internal/img"
)

// clipboardTimeout bounds how long a clipboard tool may take, so a hung or
// hostile wl-copy/xclip fails loudly instead of wedging the caller's shell.
// Generous on purpose: a real clipboard write is near-instant, and the tools
// fork and return long before this.
const clipboardTimeout = 20 * time.Second

// clipboardCommand returns the external program and arguments that read a PNG
// on standard input and place it on the system clipboard, choosing wl-copy
// under Wayland and xclip under X11 (preferring whichever matches the running
// session, then whatever is installed). ok is false when no supported tool is
// found on the PATH.
func clipboardCommand() (name string, args []string, ok bool) {
	wlCopy := func() (string, []string, bool) {
		if p, err := exec.LookPath("wl-copy"); err == nil {
			return p, []string{"--type", "image/png"}, true
		}
		return "", nil, false
	}

	xclip := func() (string, []string, bool) {
		if p, err := exec.LookPath("xclip"); err == nil {
			return p, []string{"-selection", "clipboard", "-target", "image/png", "-in"}, true
		}
		return "", nil, false
	}

	// Prefer the tool that matches the active session, but fall back to the
	// other so an unusual setup (e.g. Xwayland) still works if its tool is the
	// only one installed.
	first, second := xclip, wlCopy
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		first, second = wlCopy, xclip
	}

	if n, a, ok := first(); ok {
		return n, a, true
	}
	return second()
}

// copyToClipboard renders the scaffold to PNG and pipes it into the chosen
// clipboard tool.
//
// Output must never be read through a pipe: both wl-copy and xclip fork a
// background process that keeps serving the selection and inherits this
// command's file descriptors, so a captured stdout/stderr would keep that pipe
// open and block until the clipboard is replaced (the classic "xclip in $(...)
// hangs" trap). stdout is discarded; stderr is passed through only when it is a
// terminal, so a caller like `out=$(termshot -b ... 2>&1)` does not hang on the
// inherited descriptor. The tools must also run in their default backgrounding
// mode, never a foreground one.
func copyToClipboard(scaffold img.Scaffold) error {
	name, args, ok := clipboardCommand()
	if !ok {
		return fmt.Errorf("no clipboard tool found on PATH; install wl-clipboard (Wayland) or xclip (X11)")
	}

	var png bytes.Buffer
	if err := scaffold.WritePNG(&png); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...) // #nosec G204 -- fixed tool names from clipboardCommand
	cmd.Stdin = &png
	cmd.Stdout = nil
	if term.IsTerminal(int(os.Stderr.Fd())) {
		cmd.Stderr = os.Stderr
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy image to clipboard via %s: %w", name, err)
	}

	return nil
}

func init() {
	// Always register the flag so it is discoverable in --help and a missing
	// tool produces the actionable error from copyToClipboard, rather than
	// cobra's opaque "unknown flag".
	rootCmd.Flags().BoolP("clipboard", "b", false, "copy termshot to clipboard, overrules filename option")
	saveToClipboard = copyToClipboard
}
