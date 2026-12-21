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

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestOSCStripper(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"plain text untouched", "hello world", "hello world"},
		{"osc title with BEL removed", "a\x1b]0;my title\x07b", "ab"},
		{"osc title with ST removed", "a\x1b]0;my title\x1b\\b", "ab"},
		{
			"conpty-style whoami output",
			"\x1b[?25l\x1b[2J\x1b[H" + "domain\\user" + "\x1b]0;C:\\WINDOWS\\SYSTEM32\\whoami.exe\x07" + "\x1b[?25h",
			"\x1b[?25l\x1b[2J\x1b[Hdomain\\user\x1b[?25h",
		},
		{"csi color sequences preserved", "\x1b[31mred\x1b[0m", "\x1b[31mred\x1b[0m"},
		{"lone ESC preserved", "x\x1by", "x\x1by"},
		{"trailing ESC preserved at EOF", "x\x1b", "x\x1b"},
		{"multiple osc removed", "\x1b]0;one\x07A\x1b]2;two\x07B", "AB"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Read the whole stream in one pass.
			got, err := io.ReadAll(newOSCStripper(strings.NewReader(tc.in)))
			if err != nil {
				t.Fatalf("ReadAll: %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("one-shot: got %q, want %q", got, tc.want)
			}

			// Read one byte at a time to exercise sequences split across reads.
			got, err = io.ReadAll(newOSCStripper(iotest.OneByteReader(strings.NewReader(tc.in))))
			if err != nil {
				t.Fatalf("ReadAll (one-byte): %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("one-byte: got %q, want %q", got, tc.want)
			}
		})
	}
}
