package form_test

import (
	"testing"

	"github.com/gechr/primer/form"
	"github.com/gechr/primer/key"
	"github.com/stretchr/testify/require"
)

func TestFooterActionsFollowFocusAndValidation(t *testing.T) {
	t.Parallel()

	m := form.New(form.Config{
		Fields:         []form.FieldSpec{{Options: []string{"one", "two"}}, {}},
		ConfirmDiscard: true, Width: 32,
	})
	message, hints := m.Footer()
	require.Empty(t, message)
	require.Equal(t, []form.FooterHint{
		{Key: key.Enter, Desc: "next", Enabled: true},
		{Key: key.ArrowsLeftRight, Desc: "choose"},
		{Key: key.ArrowsVertical, Desc: "navigate"},
		{Key: key.Esc, Desc: "cancel", Enabled: true},
	}, hints)
	require.Equal(t, form.EventNone, press(t, &m, key.Replay(hints[0].Key)))
	_, hints = m.Footer()
	require.Equal(t, form.FooterHint{Key: key.Enter, Desc: "submit", Enabled: true}, hints[0])
	require.Equal(t, form.EventNone, press(t, &m, key.Replay(hints[0].Key)))
	typeText(t, &m, "ready")
	require.Equal(t, form.EventSubmit, press(t, &m, key.Replay(hints[0].Key)))

	require.Equal(t, form.EventConfirmDiscard, press(t, &m, esc))
	_, hints = m.Footer()
	require.NotEmpty(t, hints)
	for _, hint := range hints {
		require.False(t, hint.Enabled)
	}
	m.ResolveDiscard(false)
	_, hints = m.Footer()
	require.True(t, hints[0].Enabled)
}

func TestCycleFooterIgnoresMultilineFlag(t *testing.T) {
	t.Parallel()

	m := form.New(form.Config{
		Fields:      []form.FieldSpec{{Options: []string{"one", "two"}, Multiline: true}},
		EditorHatch: true, Width: 32,
	})
	_, hints := m.Footer()
	require.Contains(t, hints, form.FooterHint{Key: key.CtrlE, Desc: "editor"})
	require.Equal(t, form.EventNone, press(t, &m, ctrlE))
	require.Equal(t, form.FooterHint{Key: key.Enter, Desc: "submit", Enabled: true}, hints[0])
	require.Equal(t, form.EventSubmit, press(t, &m, key.Replay(hints[0].Key)))
}

func TestFooterExposesStatusAndEditor(t *testing.T) {
	t.Parallel()

	var m form.Model
	message, hints := m.Footer()
	require.Empty(t, message)
	require.Empty(t, hints)
	m = form.New(form.Config{
		Fields: []form.FieldSpec{{}, {Multiline: true}}, EditorHatch: true, Width: 32,
	})
	m.SetSubmitting("*")
	message, hints = m.Footer()
	require.Equal(t, "* submitting…", message)
	require.Equal(t, message, m.Foot())
	require.Empty(t, hints)
	m.SetError("try again")
	message, hints = m.Footer()
	require.Equal(t, "try again", message)
	editor := form.FooterHint{Key: key.CtrlE, Desc: "editor"}
	require.Contains(t, hints, editor)
	press(t, &m, tab)
	_, hints = m.Footer()
	editor.Enabled = true
	require.Contains(t, hints, editor)
	require.Equal(t, form.EventEditor, press(t, &m, key.Replay(editor.Key)))
}

func TestFooterSuggestionActions(t *testing.T) {
	t.Parallel()

	m := mentionForm(nil)
	typeAndFetch(t, &m, "@a")
	_, hints := m.Footer()
	require.Equal(t, []form.FooterHint{
		{Key: key.ArrowsVertical, Desc: "choose"},
		{Key: key.Enter, Desc: "insert", Enabled: true},
		{Key: key.Esc, Desc: "dismiss", Enabled: true},
	}, hints)
	require.Equal(t, form.EventNone, press(t, &m, key.Replay(hints[1].Key)))
	require.Equal(t, "@alice", m.Value(0))
}
