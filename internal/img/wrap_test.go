package img

import (
	"strings"
	"testing"
)

// TestWrapDoesNotExceedColumns locks in the fix for the wrap off-by-one: once
// content wraps, every line (including wrapped ones after the first) must hold
// at most the configured column count, not one more. Nine characters at four
// columns is the smallest input that exposed the old "columns+1" bug on the
// second line.
func TestWrapDoesNotExceedColumns(t *testing.T) {
	const columns = 4

	s := NewImageCreator()
	s.SetColumns(columns)
	if err := s.AddContent(strings.NewReader(strings.Repeat("a", 9))); err != nil {
		t.Fatal(err)
	}

	var sb strings.Builder
	for _, cr := range s.content {
		sb.WriteRune(cr.Symbol)
	}

	for i, line := range strings.Split(sb.String(), "\n") {
		if len(line) > columns {
			t.Errorf("line %d has %d columns (%q), want <= %d", i, len(line), line, columns)
		}
	}
}
