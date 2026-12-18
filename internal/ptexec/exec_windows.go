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

//go:build windows

package ptexec

import (
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"

	"github.com/UserExistsError/conpty"
	"golang.org/x/term"
)

// shellCommand and shellCommandFlag are used to run a command that contains a
// space (e.g. a pipe) through a shell. On Windows this is the command
// interpreter from %COMSPEC% (cmd.exe) with the `/c` flag.
var (
	shellCommand     = defaultShell()
	shellCommandFlag = "/c"
)

func defaultShell() string {
	if s := os.Getenv("COMSPEC"); s != "" {
		return s
	}

	return "cmd.exe"
}

// start launches the configured command attached to a Windows pseudo console
// (ConPTY) and returns the pseudo console together with a cleanup function.
// Unlike Unix, Windows has no SIGWINCH, so the pseudo console keeps the size
// it was created with for the lifetime of the command.
func (c *PseudoTerminal) start() (io.ReadWriteCloser, func(), error) {
	if !conpty.IsConPtyAvailable() {
		return nil, nil, fmt.Errorf("pseudo console (ConPTY) is not available; Windows 10 (build 17763) or newer is required")
	}

	width, height := c.windowSize()

	cpty, err := conpty.Start(
		buildCommandLine(c.name, c.args),
		conpty.ConPtyDimensions(width, height),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to start pseudo console: %w", err)
	}

	cleanup := func() { _ = cpty.Close() }
	return cpty, cleanup, nil
}

// windowSize determines the pseudo console size: the current console size by
// default, overridden by any fixed columns/rows that were configured.
func (c *PseudoTerminal) windowSize() (int, int) {
	width, height := 80, 25
	if w, h, err := term.GetSize(int(os.Stdout.Fd())); err == nil && w > 0 && h > 0 {
		width, height = w, h
	}

	if c.cols != 0 {
		width = int(c.cols)
	}

	if c.rows != 0 {
		height = int(c.rows)
	}

	return width, height
}

// buildCommandLine joins the command and its arguments into a single
// command-line string using Windows argument quoting rules.
func buildCommandLine(name string, args []string) string {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, syscall.EscapeArg(name))
	for _, a := range args {
		parts = append(parts, syscall.EscapeArg(a))
	}

	return strings.Join(parts, " ")
}
