package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/raqeebshafeeque/flowd/internal/domain"
	"github.com/raqeebshafeeque/flowd/internal/planner"
)

// The scratchpad is a page of loose notes that belong to no day: a video to
// watch later, a half idea. n opens it from any day. a saves a new line, d
// deletes the selected one after asking, and p plans the selected note as an
// item for today, which removes it from the scratchpad. Esc closes it.

// noteMode is what the scratchpad is doing with the keys.
type noteMode int

const (
	browsing noteMode = iota
	adding
	promoting
	deletingNote
)

// notesPanel is the open scratchpad.
type notesPanel struct {
	loaded  bool
	err     error
	notes   []domain.Note
	cursor  int
	offset  int
	mode    noteMode
	input   field
	problem string // why the last save was refused
	saving  bool
}

// notesMsg is the scratchpad as read.
type notesMsg struct {
	notes []domain.Note
	err   error
}

// noteDoneMsg is the result of a change to the scratchpad, with the
// scratchpad as read afterwards.
type noteDoneMsg struct {
	kind    noteMode
	err     error
	result  planner.Result
	notes   []domain.Note
	readErr error
}

func (m *model) readNotes() tea.Cmd {
	return func() tea.Msg {
		notes, err := m.client.Notes(m.ctx)
		return notesMsg{notes, err}
	}
}

func (m *model) openNotes() tea.Cmd {
	m.notes, m.details = &notesPanel{}, false
	return m.readNotes()
}

func (m *model) receiveNotes(msg notesMsg) {
	p := m.notes
	if p == nil || p.saving {
		return
	}
	p.loaded, p.err = true, msg.err
	if msg.err == nil {
		p.notes = msg.notes
		p.cursor = min(p.cursor, max(0, len(p.notes)-1))
	}
}

// receiveNoteDone takes the result of an add, a delete or a promotion.
func (m *model) receiveNoteDone(msg noteDoneMsg) tea.Cmd {
	var cmd tea.Cmd
	confirmed := msg.err == nil || msg.result.Outcome == planner.Confirmed
	if msg.kind == promoting && confirmed {
		m.selected = msg.result.Item.ID
		cmd = m.read() // the item is on today
	}
	if msg.result.Outcome == planner.Unconfirmed {
		m.popup(errors.Join(planner.ErrStillUnknown, msg.err))
	}
	p := m.notes
	if p == nil {
		return cmd
	}
	p.saving = false
	if msg.readErr == nil {
		p.notes = msg.notes
	}
	if !confirmed {
		p.problem = describe(msg.err)
		if msg.kind == deletingNote {
			p.mode = browsing
		}
		p.cursor = min(p.cursor, max(0, len(p.notes)-1))
		return cmd
	}
	p.problem, p.mode = "", browsing
	switch msg.kind {
	case adding:
		p.cursor = max(0, len(p.notes)-1)
	}
	p.cursor = min(p.cursor, max(0, len(p.notes)-1))
	return cmd
}

// noteKey handles every key while the scratchpad is open.
func (m *model) noteKey(msg tea.KeyPressMsg) tea.Cmd {
	p := m.notes
	key := msg.String()
	if p.saving {
		return nil
	}
	switch p.mode {
	case adding, promoting:
		switch key {
		case "esc":
			p.mode, p.problem = browsing, ""
		case "enter":
			return m.submitNote()
		default:
			if !p.input.edit(key) && msg.Text != "" {
				p.input.insert(msg.Text)
			}
		}
		return nil
	case deletingNote:
		switch key {
		case "y":
			return m.deleteNote()
		case "n", "esc":
			p.mode = browsing
		}
		return nil
	}
	p.problem = ""
	switch key {
	case "q":
		return tea.Quit
	case "esc":
		m.notes = nil
	case "j", "down":
		p.cursor = min(p.cursor+1, max(0, len(p.notes)-1))
	case "k", "up":
		p.cursor = max(p.cursor-1, 0)
	case "a":
		if p.loaded && p.err == nil {
			p.mode, p.input, p.problem = adding, field{}, ""
		}
	case "p":
		if len(p.notes) > 0 && !m.busy() {
			p.mode, p.input, p.problem = promoting, field{}, ""
		}
	case "d":
		if len(p.notes) > 0 {
			p.mode, p.problem = deletingNote, ""
		}
	}
	return nil
}

func (m *model) submitNote() tea.Cmd {
	p := m.notes
	text, kind := p.input.value(), p.mode
	var id domain.ID
	if kind == promoting {
		id = p.notes[p.cursor].ID
	}
	p.saving, p.problem = true, ""
	return func() tea.Msg {
		var done noteDoneMsg
		done.kind = kind
		if kind == adding {
			_, done.err = m.client.AddNote(m.ctx, text)
		} else {
			done.result, done.err = m.client.PromoteNote(m.ctx, id, text)
		}
		done.notes, done.readErr = m.client.Notes(m.ctx)
		return done
	}
}

func (m *model) deleteNote() tea.Cmd {
	p := m.notes
	id := p.notes[p.cursor].ID
	p.saving = true
	return func() tea.Msg {
		done := noteDoneMsg{kind: deletingNote, err: m.client.DeleteNote(m.ctx, id)}
		done.notes, done.readErr = m.client.Notes(m.ctx)
		return done
	}
}

// notesBody draws the scratchpad in place of the day, and returns where the
// caret goes, if an input is open. The panel under the list only exists
// while there is something to show in it: the input after a or p, a problem
// with the last change, or the whole text of a note too long for its row.
func (m *model) notesBody(width, height int) ([]string, int, int) {
	p := m.notes
	var tail []string
	caretRow, caretCol := -1, 0
	switch p.mode {
	case adding, promoting:
		label, inputWidth := "New note", width-labelWidth-2
		if p.mode == promoting {
			label = "Duration"
		}
		text, col := p.input.window(inputWidth)
		if p.mode == promoting && text == "" {
			text = m.style.paint("muted", "e.g. 30m, 1h, 1h30m")
		}
		caretRow, caretCol = len(tail), 1+labelWidth+col
		tail = append(tail, " "+m.style.paint("selected", label)+strings.Repeat(" ", labelWidth-len(label))+text)
		if p.problem != "" {
			for _, line := range wrap(p.problem, inputWidth) {
				tail = append(tail, strings.Repeat(" ", 1+labelWidth)+m.style.paint("error", line))
			}
		} else if p.mode == promoting {
			tail = append(tail, strings.Repeat(" ", 1+labelWidth)+m.style.paint("muted", ansi.Truncate("Plan it for today: "+p.notes[p.cursor].Title(), inputWidth, "…")))
		}
	default:
		switch {
		case p.problem != "":
			for _, line := range wrap(p.problem, width-2) {
				tail = append(tail, " "+m.style.paint("error", line))
			}
		case p.loaded && len(p.notes) > 0 && ansi.StringWidth(p.notes[p.cursor].Text) > width-5:
			for _, line := range wrap(p.notes[p.cursor].Text, width-2) {
				tail = append(tail, " "+line)
			}
		}
	}
	tail = tail[:min(len(tail), max(0, height-6))]
	if len(tail) > 0 {
		tail = append([]string{m.style.paint("border", strings.Repeat("─", width))}, tail...)
		caretRow = max(caretRow, -1)
		if caretRow >= 0 {
			caretRow++
		}
	}
	rows := []string{"", " " + m.style.paint("heading", "Scratchpad") + m.style.paint("muted", "  notes that belong to no day"), " " + m.style.paint("border", strings.Repeat("─", width-2))}
	listHeight := max(1, height-len(rows)-len(tail))
	switch {
	case p.err != nil:
		rows = append(rows, " "+m.style.paint("error", planner.Describe(p.err).Summary))
	case !p.loaded:
		rows = append(rows, " "+m.style.paint("muted", "Reading…"))
	case len(p.notes) == 0:
		rows = append(rows, "", " Nothing saved yet.", m.style.paint("muted", " Press a to save a line for later."))
	default:
		p.offset = min(max(p.offset, p.cursor-listHeight+1), p.cursor)
		for i := p.offset; i < len(p.notes) && i < p.offset+listHeight; i++ {
			marker, text := "  ", ansi.Truncate(p.notes[i].Text, width-5, "…")
			if i == p.cursor {
				marker, text = m.style.paint("selected", "> "), m.style.paint("selected", text)
			}
			rows = append(rows, " "+marker+text)
		}
	}
	rows = pad(rows, height-len(tail))
	if caretRow >= 0 {
		caretRow += len(rows)
	}
	return pad(append(rows, tail...), height), caretRow, caretCol
}

// notesFooter offers what the scratchpad can do right now.
func (m *model) notesFooter() string {
	p := m.notes
	switch {
	case p.saving:
		return " Saving…"
	case p.mode == adding:
		return " save [enter]  back [esc]"
	case p.mode == promoting:
		return " plan for today [enter]  back [esc]"
	case p.mode == deletingNote:
		return " Delete this note?  yes [y]  no [n]"
	case len(p.notes) == 0:
		return " add [a]  back [esc]  quit [q]"
	}
	return " add [a]  plan for today [p]  delete [d]  move [j/k]  back [esc]  quit [q]"
}
