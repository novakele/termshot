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

package ptexec

import "io"

const (
	escByte = 0x1b // ESC
	belByte = 0x07 // BEL
)

type oscState int

const (
	stNormal        oscState = iota // outside any escape sequence
	stAfterESC                      // seen ESC, deciding whether an OSC follows
	stInOSC                         // inside OSC, discarding until terminator
	stInOSCAfterESC                 // inside OSC, seen ESC (possible ST = ESC \)
)

// oscStripper is an io.Reader that removes OSC escape sequences
// (ESC ] ... terminated by BEL or ST) from the wrapped stream. Terminal
// emulators use OSC to, for example, set the window title; Windows ConPTY
// emits such a sequence for every command. bunt does not strip OSC, so
// without this filter the sequence would be rendered as literal text in the
// screenshot. All other bytes, including CSI (ESC [ ...) sequences, are passed
// through unchanged.
type oscStripper struct {
	src   io.Reader
	state oscState
	out   []byte
	in    [4096]byte
}

func newOSCStripper(r io.Reader) io.Reader {
	return &oscStripper{src: r, state: stNormal}
}

func (s *oscStripper) Read(p []byte) (int, error) {
	for len(s.out) == 0 {
		n, err := s.src.Read(s.in[:])
		if n > 0 {
			s.process(s.in[:n])
		}

		if err != nil {
			// At end of input a withheld ESC (seen but not yet decided) must
			// still be emitted, or the final byte of the stream is lost.
			if s.state == stAfterESC {
				s.out = append(s.out, escByte)
				s.state = stNormal
			}

			if len(s.out) == 0 {
				return 0, err
			}

			break
		}
	}

	n := copy(p, s.out)
	s.out = s.out[n:]
	return n, nil
}

func (s *oscStripper) process(data []byte) {
	for _, b := range data {
		switch s.state {
		case stNormal:
			if b == escByte {
				s.state = stAfterESC
			} else {
				s.out = append(s.out, b)
			}

		case stAfterESC:
			switch b {
			case ']':
				s.state = stInOSC

			case escByte:
				// Withheld ESC was not an OSC start; emit it and stay,
				// since this new ESC may itself begin a sequence.
				s.out = append(s.out, escByte)

			default:
				// Not an OSC: emit the withheld ESC and this byte as-is, so
				// CSI and other sequences reach bunt untouched.
				s.out = append(s.out, escByte, b)
				s.state = stNormal
			}

		case stInOSC:
			switch b {
			case belByte:
				s.state = stNormal

			case escByte:
				s.state = stInOSCAfterESC
			}

		case stInOSCAfterESC:
			switch b {
			case '\\':
				s.state = stNormal // ST terminator (ESC \)

			case escByte:
				// stay, another ESC

			default:
				s.state = stInOSC
			}
		}
	}
}
