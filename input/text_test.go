package input_test

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/gechr/primer/input"
	"github.com/stretchr/testify/require"
)

func typeText(t *testing.T, update func(tea.Msg) tea.Cmd, text string) {
	t.Helper()
	update(tea.KeyPressMsg{Text: text})
}

func TestLineTypesAndBackspaces(t *testing.T) {
	t.Parallel()

	l := input.NewLine("> ", "hint")
	typeText(t, l.Update, "abcd")
	l.Update(tea.KeyPressMsg{Code: tea.KeyBackspace})
	require.Equal(t, "abc", l.Value())
}

func TestLineSetValueAppendsAtEnd(t *testing.T) {
	t.Parallel()

	l := input.NewLine("", "")
	l.SetValue("status = done")
	typeText(t, l.Update, "!")
	require.Equal(t, "status = done!", l.Value())
}

func TestLineBeforeCursorFollowsPosition(t *testing.T) {
	t.Parallel()

	l := input.NewLine("", "")
	typeText(t, l.Update, "hello @al")
	require.Equal(t, "hello @al", l.BeforeCursor())
	l.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	require.Equal(t, "hello @a", l.BeforeCursor())
}

func TestLineReplaceBeforeCursorKeepsSuffix(t *testing.T) {
	t.Parallel()

	l := input.NewLine("", "")
	typeText(t, l.Update, "@al tail")
	for range len(" tail") {
		l.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	}
	l.ReplaceBeforeCursor(len("@al"), "@alice")
	require.Equal(t, "@alice tail", l.Value())
	// The cursor sits at the end of the replacement, not the end of the line.
	require.Equal(t, "@alice", l.BeforeCursor())
}

func TestLineSetWidthClampsNonPositive(t *testing.T) {
	t.Parallel()

	l := input.NewLine("/", "")
	l.SetWidth(-5) // a too-narrow pane must not panic the textinput
	typeText(t, l.Update, "ok")
	l.View()
	require.Equal(t, "ok", l.Value())
}

func TestLinePasteInserts(t *testing.T) {
	t.Parallel()

	l := input.NewLine("", "")
	l.Update(tea.PasteMsg{Content: "pasted text"})
	require.Equal(t, "pasted text", l.Value())
}

func TestLineSuggestionsRoundTrip(t *testing.T) {
	t.Parallel()

	l := input.NewLine("", "")
	l.SetSuggestions([]string{"alpha", "beta"})
	require.Equal(t, []string{"alpha", "beta"}, l.Suggestions())
}

func TestAreaCollectsMultilineText(t *testing.T) {
	t.Parallel()

	a := input.NewArea("hint", 40, 4)
	typeText(t, a.Update, "first")
	a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	typeText(t, a.Update, "second")
	require.Equal(t, "first\nsecond", a.Value())
}

func TestAreaRendersWithoutGutter(t *testing.T) {
	t.Parallel()

	a := input.NewArea("hint", 40, 4)
	view := a.View()
	require.Zero(t, strings.Count(view, "┃"))
	require.Zero(t, strings.Count(view, "│"))
}

func TestAreaCanRenderPromptAndLineNumbers(t *testing.T) {
	t.Parallel()

	a := input.NewArea(
		"hint",
		40,
		4,
		input.WithAreaPrompt("┃ "),
		input.WithAreaLineNumbers(true),
	)
	view := a.View()
	require.Equal(t, 4, strings.Count(view, "┃"))
	require.Equal(t, 1, strings.Count(view, "1"))
}

func TestAreaStartsAtRequestedHeightAndExpands(t *testing.T) {
	t.Parallel()

	a := input.NewArea("", 40, 3)
	require.Len(t, strings.Split(a.View(), "\n"), 3)
	typeText(t, a.Update, "one")
	for range 3 {
		a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		typeText(t, a.Update, "next")
	}
	require.Len(t, strings.Split(a.View(), "\n"), 4)
}

func TestAreaBeforeCursorIsCurrentLine(t *testing.T) {
	t.Parallel()

	a := input.NewArea("", 40, 4)
	typeText(t, a.Update, "first")
	a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	typeText(t, a.Update, "sec")
	require.Equal(t, "sec", a.BeforeCursor())
}

func TestAreaReplaceBeforeCursorSwapsToken(t *testing.T) {
	t.Parallel()

	a := input.NewArea("", 40, 4)
	typeText(t, a.Update, "ping @al")
	a.ReplaceBeforeCursor(len("@al"), "@alice")
	require.Equal(t, "ping @alice", a.Value())
}

// A click on a soft-wrapped row must land in that row, not snap back to the
// first visual row of the logical line.
func TestAreaSetCursorAtLandsOnWrappedRow(t *testing.T) {
	t.Parallel()

	a := input.NewArea("", 20, 3)
	a.SetValue(strings.Repeat("a", 50))

	a.SetCursorAt(1, 2) // second visual row, 2 columns in
	require.Greater(t, len(a.BeforeCursor()), 10)

	a.SetCursorAt(0, 2) // back to the first visual row
	require.Len(t, a.BeforeCursor(), 2)
}

func TestMouseCaretUsesDisplayCells(t *testing.T) {
	t.Parallel()
	const value = "\u53f0e\u0301🧑‍💻1️⃣z"
	for _, tc := range []struct {
		col    int
		before string
	}{
		{0, ""},
		{1, ""},
		{2, "\u53f0"},
		{3, "\u53f0e\u0301"},
		{4, "\u53f0e\u0301"},
		{5, "\u53f0e\u0301🧑‍💻"},
		{6, "\u53f0e\u0301🧑‍💻1️⃣"},
		{7, value},
		{20, value},
	} {
		l := input.NewLine("", "")
		l.SetValue(value)
		l.SetCursorAt(tc.col)
		require.Equal(t, tc.before, l.BeforeCursor(), "line at column %d", tc.col)

		a := input.NewArea("", 30, 2)
		a.SetValue("first\n" + value)
		a.SetCursorAt(1, tc.col)
		require.Equal(t, tc.before, a.BeforeCursor(), "area at column %d", tc.col)
	}
}

func TestLineClickInScrolledText(t *testing.T) {
	t.Parallel()
	l := input.NewLine("> ", "")
	l.SetWidth(6)
	l.SetValue("012345\u53f0xy")
	require.Equal(t, "> 5\u53f0xy ", ansi.Strip(l.View()))
	l.SetCursorAt(5) // prompt + one digit + the wide glyph
	require.Equal(t, "012345\u53f0", l.BeforeCursor())

	l.SetWidth(20)
	l.SetCursorAt(2) // first text cell after the prompt
	require.Empty(t, l.BeforeCursor())
}

func TestAreaClickStaysOnWrappedRow(t *testing.T) {
	t.Parallel()
	a := input.NewArea("", 8, 3)
	a.SetValue("ab \u53f0\u53f0\u53f0 xy")
	a.SetCursorAt(0, 7)
	require.Equal(t, 0, a.CursorRow())
	a.SetCursorAt(1, 2)
	require.Equal(t, "ab \u53f0", a.BeforeCursor())
}

func TestLineClickBesideClippedFlag(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		col    int
		before string
	}{{0, "a"}, {1, "a"}, {2, "a🇦🇺"}, {3, "a🇦🇺x"}} {
		l := input.NewLine("", "")
		l.SetWidth(4)
		l.SetValue("a🇦🇺xy")
		require.Equal(t, "🇺xy ", ansi.Strip(l.View()))
		l.SetCursorAt(tc.col)
		require.Equal(t, tc.before, l.BeforeCursor())
	}
}

func TestAreaVerticalMovementFollowsClick(t *testing.T) {
	t.Parallel()
	a := input.NewArea("", 20, 4)
	a.SetValue("012345\nabcdef\nghijkl")
	a.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	a.SetCursorAt(0, 2)
	a.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	require.Equal(t, "ab", a.BeforeCursor())
}
