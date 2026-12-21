// Copyright © 2020 The Homeport Team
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

package ptexec

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/mattn/go-isatty"
	"golang.org/x/term"
)

// PseudoTerminal defines the setup for a command to be run in a pseudo
// terminal, e.g. terminal size, or output settings
type PseudoTerminal struct {
	name string
	args []string

	cols   uint16
	rows   uint16
	resize bool

	stdout io.Writer
}

// New creates a new pseudo terminal builder
func New() *PseudoTerminal {
	return &PseudoTerminal{
		resize: true,
		stdout: os.Stdout,
	}
}

// Cols sets the width/columns for the pseudo terminal
func (c *PseudoTerminal) Cols(cols uint16) *PseudoTerminal {
	c.cols = cols
	return c
}

// Rows sets the lines/rows for the pseudo terminal
func (c *PseudoTerminal) Rows(rows uint16) *PseudoTerminal {
	c.rows = rows
	return c
}

// Stdout sets the writer to be used for the standard output
func (c *PseudoTerminal) Stdout(stdout io.Writer) *PseudoTerminal {
	c.stdout = stdout
	return c
}

// Command sets the command and arguments to be used
func (c *PseudoTerminal) Command(name string, args ...string) *PseudoTerminal {
	c.name = name
	c.args = args
	return c
}

// Run runs the provided command/script with the given arguments in a pseudo
// terminal (PTY) so that the behavior is the same if it would be executed
// in a terminal. The pseudo terminal backend is platform specific (see
// exec_unix.go and exec_windows.go).
func (c *PseudoTerminal) Run() ([]byte, error) {
	if c.name == "" {
		return nil, fmt.Errorf("no command specified")
	}

	// Convenience hack in case command contains a space, for example in case
	// typical construct like "foo | grep" are used. The shell to use is
	// platform specific.
	if strings.Contains(c.name, " ") {
		c.args = []string{
			shellCommandFlag,
			strings.Join(append(
				[]string{c.name},
				c.args...,
			), " "),
		}
		c.name = shellCommand
	}

	// Set RAW mode for Stdin (supported on Unix and Windows via x/term)
	if isTerminal(os.Stdin) {
		oldState, rawErr := term.MakeRaw(int(os.Stdin.Fd()))
		if rawErr != nil {
			return nil, fmt.Errorf("failed to enable RAW mode for Stdin: %w", rawErr)
		}

		// And make sure to restore the original mode eventually
		defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }()
	}

	// Start the command attached to a platform-specific pseudo terminal. The
	// backend also wires standard input into the pseudo terminal in a way that
	// is correct for the platform (closing the master on Unix to propagate
	// EOF, but not on Windows where that would race the output read). The
	// returned cleanup function stops any resize watcher and releases the
	// pseudo terminal once the output has been fully read.
	pt, cleanup, err := c.start()
	if err != nil {
		return nil, err
	}
	defer cleanup()

	var buf bytes.Buffer
	if err = copyOutput(io.MultiWriter(c.stdout, &buf), pt); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func copyOutput(dst io.Writer, src io.Reader) error {
	_, err := io.Copy(dst, src)
	if err != nil && benignReadError(err) {
		// The pseudo terminal was torn down while the output was being read,
		// after the child process had already finished. The content is
		// already captured, so treat it the same as a clean EOF. What counts
		// as such an error is platform specific (benignReadError).
		return nil
	}

	return err
}

func isTerminal(f *os.File) bool {
	return isatty.IsTerminal(f.Fd()) ||
		isatty.IsCygwinTerminal(f.Fd())
}

func isCI() bool {
	// Treat any non-empty CI value other than an explicit falsey one as "in
	// CI". GitHub Actions sets CI=true, but other systems use CI=1 or True.
	ci, ok := os.LookupEnv("CI")
	return ok && ci != "" && ci != "false" && ci != "0"
}
