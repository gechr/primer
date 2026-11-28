package input

import (
	"sort"
	"strings"
	"unicode/utf8"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lg "charm.land/lipgloss/v2"
	"github.com/rivo/uniseg"
)

// Line is a single-line input. The zero value is not usable; construct with
// NewLine.
type Line struct {
	ti textinput.Model
}

// NewLine builds a focused single-line input with the given prompt and
// placeholder.
func NewLine(prompt, placeholder string) Line {
	ti := textinput.New()
	ti.Prompt = prompt
	ti.Placeholder = placeholder
	ti.Focus()
	return Line{ti: ti}
}

// Focus and Blur hand keyboard ownership to or away from the field, for
// forms where two inputs share one modal.
func (l *Line) Focus() { l.ti.Focus() }

// Blur removes focus (the cursor stops rendering).
func (l *Line) Blur() { l.ti.Blur() }

// SetValue replaces the content and moves the cursor to the end (the natural
// spot when prefilling, e.g. the current title for an edit).
func (l *Line) SetValue(s string) {
	l.ti.SetValue(s)
	l.ti.CursorEnd()
}

// Value returns the current content.
func (l *Line) Value() string { return l.ti.Value() }

// SetWidth makes the field render exactly w columns, clamped to at least one so
// a too-narrow pane can never push a negative width into the textinput (which
// panics on View). textinput.View draws one column wider than its set width -
// a trailing cell for the end-of-line cursor - so the set width is one less
// than w; a boxed caller budgets exactly w and the field fills it without
// overrunning the frame.
func (l *Line) SetWidth(w int) {
	if w < 1 {
		w = 1
	}
	l.ti.SetWidth(max(1, w-1))
	l.ti.SetCursor(l.ti.Position()) // Reflow the visible text at the new width.
}

// BeforeCursor returns the content up to the cursor, for token detection
// (e.g. an autocomplete trigger word being typed).
func (l *Line) BeforeCursor() string {
	v := []rune(l.ti.Value())
	pos := min(l.ti.Position(), len(v))
	return string(v[:pos])
}

// ReplaceBeforeCursor swaps the n runes before the cursor for s, leaving the
// cursor at the end of s - how an autocomplete acceptance lands.
func (l *Line) ReplaceBeforeCursor(n int, s string) {
	v := []rune(l.ti.Value())
	pos := min(l.ti.Position(), len(v))
	n = min(n, pos)
	pre := append([]rune{}, v[:pos-n]...)
	pre = append(pre, []rune(s)...)
	at := len(pre)
	l.ti.SetValue(string(append(pre, v[pos:]...)))
	l.ti.SetCursor(at)
}

// SetCursorAt places the caret at a display column in the rendered field.
func (l *Line) SetCursorAt(col int) {
	value := l.Value()
	x := max(0, col-lg.Width(l.ti.Prompt))
	if width := l.ti.Width(); width > 0 {
		x = min(x, width)
	}
	first := l.firstVisibleRune(value)
	pos := 0
	for g := uniseg.NewGraphemes(value); g.Next(); {
		glyph, width := g.Str(), g.Width()
		end := pos + utf8.RuneCountInString(glyph)
		if end > first {
			// Bubbles can scroll part of a grapheme off the left edge. Count
			// only the cells still displayed, but place the caret on a boundary.
			if pos < first {
				width = uniseg.StringWidth(string([]rune(glyph)[first-pos:]))
			}
			if x < width {
				break
			}
			x -= width
		}
		pos = end
	}
	l.ti.SetCursor(pos)
}

// firstVisibleRune finds the horizontal scroll origin. On a copy of the
// widget, positions to its left scroll into view at column zero.
func (l *Line) firstVisibleRune(value string) int {
	probe := l.ti
	if probe.Width() == 0 || uniseg.StringWidth(value) <= probe.Width() {
		return 0
	}
	probe.Prompt = ""
	probe.SetVirtualCursor(false)
	probe.Focus()
	return sort.Search(probe.Position(), func(i int) bool {
		cursor := probe
		cursor.SetCursor(i + 1)
		return cursor.Cursor().X > 0
	})
}

// SetSuggestions enables ghost-text autocompletion over the given values:
// typing a prefix shows the rest faint, and the textinput's accept binding
// (tab / ctrl+e / right at end) completes it.
func (l *Line) SetSuggestions(values []string) {
	l.ti.ShowSuggestions = len(values) > 0
	l.ti.SetSuggestions(values)
}

// Suggestions returns the current completion values.
func (l *Line) Suggestions() []string { return l.ti.AvailableSuggestions() }

// Update routes a message (keys, paste) into the input.
func (l *Line) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	l.ti, cmd = l.ti.Update(msg)
	return cmd
}

// View renders the input with its cursor.
func (l *Line) View() string { return l.ti.View() }

// Area is a multiline input, the in-TUI fallback when no external editor is
// configured. The zero value is not usable; construct with NewArea.
type Area struct {
	ta textarea.Model
}

// NewArea builds a focused multiline input sized for a modal. Height is its
// minimum; the area grows with its content. Line numbers and the row prompt are
// hidden unless enabled with options.
func NewArea(placeholder string, width, height int, opts ...AreaOption) Area {
	cfg := areaConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}
	ta := textarea.New()
	ta.Prompt = cfg.prompt
	ta.ShowLineNumbers = cfg.lineNumbers
	ta.Placeholder = placeholder
	ta.DynamicHeight = true
	ta.MinHeight = height
	ta.SetWidth(width)
	ta.SetHeight(height)
	ta.Focus()
	return Area{ta: ta}
}

// Focus and Blur hand keyboard ownership to or away from the area, for
// forms where two inputs share one modal.
func (a *Area) Focus() { a.ta.Focus() }

// Blur removes focus (the cursor stops rendering).
func (a *Area) Blur() { a.ta.Blur() }

// CursorRow reports the caret's visible row within the focused textarea.
func (a *Area) CursorRow() int {
	// Ask the same widget that draws the virtual cursor for its terminal
	// cursor coordinates. Only the copy changes cursor mode.
	area := a.ta
	area.SetVirtualCursor(false)
	if cursor := area.Cursor(); cursor != nil {
		return cursor.Y
	}
	return 0
}

// SetWidth reflows the text at width without moving the editing cursor.
func (a *Area) SetWidth(width int) { a.ta.SetWidth(max(1, width)) }

// SetValue replaces the content (e.g. reopening a draft).
func (a *Area) SetValue(s string) { a.ta.SetValue(s) }

// Value returns the current content.
func (a *Area) Value() string { return a.ta.Value() }

// BeforeCursor returns the current logical line up to the cursor, for token
// detection. Words never span newlines, so one line is the whole search space.
func (a *Area) BeforeCursor() string {
	rows := strings.Split(a.ta.Value(), "\n")
	row := a.ta.Line()
	if row < 0 || row >= len(rows) {
		return ""
	}
	line := []rune(rows[row])
	col := min(a.ta.Column(), len(line))
	return string(line[:col])
}

// ReplaceBeforeCursor swaps the n runes before the cursor for s. The textarea
// exposes no direct cursor repositioning after SetValue, so the cursor lands
// at the end of the buffer - exact for the dominant case of completing while
// typing at the end, approximate for a mid-text edit.
func (a *Area) ReplaceBeforeCursor(n int, s string) {
	rows := strings.Split(a.ta.Value(), "\n")
	row := a.ta.Line()
	if row < 0 || row >= len(rows) {
		return
	}
	line := []rune(rows[row])
	col := min(a.ta.Column(), len(line))
	n = min(n, col)
	rows[row] = string(line[:col-n]) + s + string(line[col:])
	a.ta.SetValue(strings.Join(rows, "\n"))
}

// SetCursorAt places the caret at a display row and column in the rendered area.
func (a *Area) SetCursorAt(row, col int) {
	// A zero-length selection is the widget's native point-to-caret operation.
	a.ta.BeginSelection(col, row)
	a.ta.EndSelection()
	// Padding after a soft-wrapped row belongs to its last grapheme. Bubbles
	// represents the end of that row as the start of the next one.
	info := a.ta.LineInfo()
	target := a.ta.Column()
	if info.RowOffset > 0 && info.ColumnOffset == 0 && a.ta.PositionAt(0, row).Col < target {
		target--
	}
	a.ta.SetCursorColumn(target) // Vertical navigation should follow the clicked column.
}

// Update routes a message into the textarea (enter inserts a newline).
func (a *Area) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	a.ta, cmd = a.ta.Update(msg)
	return cmd
}

// View renders the textarea.
func (a *Area) View() string { return a.ta.View() }
