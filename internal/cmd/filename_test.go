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

import (
	"testing"
	"time"
)

func TestExpandFilename(t *testing.T) {
	now := time.Date(2026, time.December, 18, 9, 4, 5, 0, time.UTC)

	tests := []struct {
		name     string
		template string
		args     []string
		label    string
		want     string
	}{
		{
			name:     "no placeholders is unchanged",
			template: "out.png",
			args:     []string{"git", "status"},
			want:     "out.png",
		},
		{
			name:     "command and strftime date like date(1)",
			template: "{command}_%Y-%m-%d_%H-%M-%S.png",
			args:     []string{"git", "status"},
			want:     "git_2026-12-18_09-04-05.png",
		},
		{
			name:     "built-in default template names the file after the command and time",
			template: defaultFilename,
			args:     []string{"docker", "ps"},
			want:     "docker_2026-12-18_09-04-05.png",
		},
		{
			name:     "datetime convenience token",
			template: "{command}_{datetime}.png",
			args:     []string{"dig", "+short", "example.com"},
			want:     "dig_2026-12-18_09-04-05.png",
		},
		{
			name:     "separate date and time tokens",
			template: "{command}-{date}-{time}.png",
			args:     []string{"ls"},
			want:     "ls-2026-12-18-09-04-05.png",
		},
		{
			name:     "command is the base name of a path",
			template: "{command}.png",
			args:     []string{"/usr/bin/kubectl", "get", "pods"},
			want:     "kubectl.png",
		},
		{
			name:     "single quoted command string is split on spaces",
			template: "{command}.png",
			args:     []string{"ls -la"},
			want:     "ls.png",
		},
		{
			name:     "command falls back to label when no args",
			template: "{command}_{datetime}.png",
			args:     nil,
			label:    "dig +noall +answer example.com",
			want:     "dig_2026-12-18_09-04-05.png",
		},
		{
			name:     "command falls back to termshot when nothing known",
			template: "{command}.png",
			args:     nil,
			want:     "termshot.png",
		},
		{
			name:     "unsafe characters are stripped from command",
			template: "{command}.png",
			args:     []string{"weird!name@2"},
			want:     "weirdname2.png",
		},
		{
			name:     "literal percent and unknown directive are preserved",
			template: "100%%_%q.png",
			args:     []string{"ls"},
			want:     "100%_%q.png",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := expandFilename(tt.template, tt.args, tt.label, now)
			if got != tt.want {
				t.Errorf("expandFilename(%q) = %q, want %q", tt.template, got, tt.want)
			}
		})
	}
}
