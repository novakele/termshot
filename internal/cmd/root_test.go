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

package cmd

import "testing"

func TestAutoReadStdin(t *testing.T) {
	cases := []struct {
		name       string
		args       []string
		rawRead    string
		stdinPiped bool
		want       bool
	}{
		{"no args, piped stdin", nil, "", true, true},
		{"no args, interactive stdin", nil, "", false, false},
		{"command given, piped stdin", []string{"ls"}, "", true, false},
		{"raw-read set, piped stdin", nil, "in.txt", true, false},
		{"command and raw-read, piped", []string{"ls"}, "in.txt", true, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := autoReadStdin(tc.args, tc.rawRead, tc.stdinPiped); got != tc.want {
				t.Errorf("autoReadStdin(%v, %q, %v) = %v, want %v",
					tc.args, tc.rawRead, tc.stdinPiped, got, tc.want)
			}
		})
	}
}
