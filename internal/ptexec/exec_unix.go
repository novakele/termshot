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

//go:build !windows

package ptexec

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"

	"github.com/creack/pty"
)

// shellCommand and shellCommandFlag are used to run a command that contains a
// space (e.g. a pipe) through a shell. On Unix systems this is `/bin/sh -c`.
var (
	shellCommand     = "/bin/sh"
	shellCommandFlag = "-c"
)

// benignReadError reports whether a read error from the pseudo terminal
// master can be treated as EOF. On Unix this is the known race where the
// child finishes while termshot is still reading /dev/ptmx (see
// https://github.com/creack/pty/issues/100).
func benignReadError(err error) bool {
	var perr *os.PathError
	if errors.As(err, &perr) {
		return perr.Op == "read" && perr.Path == "/dev/ptmx"
	}

	return false
}

// start launches the configured command attached to a Unix pseudo terminal,
// wires up terminal-resize handling, and returns the pseudo terminal master
// together with a cleanup function.
func (c *PseudoTerminal) start() (io.ReadWriteCloser, func(), error) {
	// #nosec G204 -- since this is exactly what we want, arbitrary commands
	cmd := exec.Command(c.name, c.args...)
	f, err := c.startPTY(cmd)
	if err != nil {
		return nil, nil, err
	}

	// Close the master exactly once, from whichever path gets there first.
	var once sync.Once
	closeMaster := func() { once.Do(func() { _ = f.Close() }) }

	// Pipe standard input into the pseudo terminal. Do NOT close the master
	// when stdin ends: it is the same fd copyOutput reads, so closing it early
	// races the teardown and silently truncates the capture (the Windows
	// backend documents the same trap). Instead signal end-of-input to the
	// child with the VEOF control character (Ctrl-D), exactly as a real
	// terminal does when the user presses it.
	go func() {
		_, _ = io.Copy(f, os.Stdin)
		_, _ = f.Write([]byte{0x04})
	}()

	// Wait for the child to exit (which also reaps it), then close the master
	// so copyOutput sees EOF only after all output has been drained.
	go func() {
		_ = cmd.Wait()
		closeMaster()
	}()

	cleanup := closeMaster

	// Support terminal resizing
	if c.resize && isTerminal(os.Stdin) {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, syscall.SIGWINCH)
		go func() {
			for range ch {
				_ = pty.InheritSize(os.Stdin, f)
			}
		}()

		ch <- syscall.SIGWINCH
		cleanup = func() {
			signal.Stop(ch)
			close(ch)
			closeMaster()
		}
	}

	return f, cleanup, nil
}

func (c *PseudoTerminal) startPTY(cmd *exec.Cmd) (*os.File, error) {
	if c.cols == 0 && c.rows == 0 {
		return pty.Start(cmd)
	}

	// Start from a reasonable default. Only when a dimension is left unfixed do
	// we need to read the real terminal size for it, which requires a
	// controlling terminal and therefore fails without one (e.g. in CI or when
	// stdout is a pipe). When both dimensions are fixed, no query is needed.
	size := &pty.Winsize{Rows: 25, Cols: 80}
	if c.rows == 0 || c.cols == 0 {
		current, err := pty.GetsizeFull(os.Stdout)
		switch {
		case err == nil:
			size = current

		// Obtaining the terminal size is prone to error in CI systems, e.g. in
		// a GitHub Actions setup or similar, so only fail if CI is not set.
		case !isCI():
			return nil, fmt.Errorf("failed to get size: %w", err)
		}
	}

	// Overwrite rows if fixed value is configured
	if c.rows != 0 {
		size.Rows = c.rows
	}

	// Overwrite columns if fixed value is configured
	if c.cols != 0 {
		size.Cols = c.cols
	}

	// With fixed rows/cols, terminal resizing support is not useful
	c.resize = false

	return pty.StartWithSize(cmd, size)
}
