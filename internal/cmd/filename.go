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
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// expandFilename replaces placeholders in a filename template so the
// screenshot can name itself. Supported placeholders:
//
//	{command}   the program being screenshotted (e.g. "git"), or the first
//	            word of --label when there is no command, else "termshot"
//	{date}      the date, 2006-01-02
//	{time}      the time, 15-04-05
//	{datetime}  {date}_{time}
//
// In addition, strftime-style codes (%Y %m %d %H %M %S ...) are expanded, so a
// template like "{command}_%Y-%m-%d_%H-%M-%S.png" works just like the output
// of `date +'%Y-%m-%d_%H-%M-%S'`. A literal percent sign is written as %%.
func expandFilename(template string, args []string, label string, now time.Time) string {
	replacer := strings.NewReplacer(
		"{command}", commandToken(args, label),
		"{datetime}", now.Format("2006-01-02_15-04-05"),
		"{date}", now.Format("2006-01-02"),
		"{time}", now.Format("15-04-05"),
	)

	return strftime(replacer.Replace(template), now)
}

// commandToken derives a short, filename-safe name for the thing being
// captured: the base name of the first word of the command (or of --label when
// there is no command), falling back to "termshot".
func commandToken(args []string, label string) string {
	source := strings.Join(args, " ")
	if strings.TrimSpace(source) == "" {
		source = label
	}

	fields := strings.Fields(source)
	if len(fields) == 0 {
		return "termshot"
	}

	token := sanitizeToken(filepath.Base(fields[0]))
	if token == "" {
		return "termshot"
	}

	return token
}

// sanitizeToken keeps only characters that are safe and unsurprising in a
// filename: letters, digits, dot, underscore and hyphen.
func sanitizeToken(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-':
			b.WriteRune(r)
		}
	}

	return b.String()
}

// strftime expands the common strftime directives in s using the given time.
// Unknown directives are left untouched, and %% becomes a literal %.
func strftime(s string, now time.Time) string {
	if !strings.ContainsRune(s, '%') {
		return s
	}

	var b strings.Builder
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		if runes[i] != '%' || i+1 >= len(runes) {
			b.WriteRune(runes[i])
			continue
		}

		i++
		switch runes[i] {
		case 'Y':
			b.WriteString(now.Format("2006"))
		case 'y':
			b.WriteString(now.Format("06"))
		case 'm':
			b.WriteString(now.Format("01"))
		case 'd':
			b.WriteString(now.Format("02"))
		case 'H':
			b.WriteString(now.Format("15"))
		case 'I':
			b.WriteString(now.Format("03"))
		case 'M':
			b.WriteString(now.Format("04"))
		case 'S':
			b.WriteString(now.Format("05"))
		case 'p':
			b.WriteString(now.Format("PM"))
		case 'A':
			b.WriteString(now.Format("Monday"))
		case 'a':
			b.WriteString(now.Format("Mon"))
		case 'B':
			b.WriteString(now.Format("January"))
		case 'b':
			b.WriteString(now.Format("Jan"))
		case 'Z':
			b.WriteString(now.Format("MST"))
		case 'z':
			b.WriteString(now.Format("-0700"))
		case 'j':
			b.WriteString(fmt.Sprintf("%03d", now.YearDay()))
		case 's':
			b.WriteString(fmt.Sprintf("%d", now.Unix()))
		case '%':
			b.WriteRune('%')
		default:
			// Unknown directive: keep it verbatim.
			b.WriteRune('%')
			b.WriteRune(runes[i])
		}
	}

	return b.String()
}
