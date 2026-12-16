package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// typed presses each character of text as a key.
func typed(text string) []tea.KeyPressMsg {
	var keys []tea.KeyPressMsg
	for _, r := range text {
		keys = append(keys, key(string(r)))
	}
	return keys
}

func openScratchpad(t *testing.T) *workspace {
	w := newWorkspace(t)
	w.refresh()
	w.m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	w.run(w.press(key("n")))
	if w.m.notes == nil {
		t.Fatal("n should open the scratchpad")
	}
	return w
}

func keep(w *workspace, text string) {
	w.press(key("a"))
	w.press(typed(text)...)
	w.run(w.press(key("enter")))
}

func TestTheScratchpadKeepsAndDeletesNotes(t *testing.T) {
	w := openScratchpad(t)
	if text := plain(w); !strings.Contains(text, "Scratchpad") || !strings.Contains(text, "Nothing saved yet") {
		t.Fatalf("got:\n%s", text)
	}
	keep(w, "watch the Go talk")
	keep(w, "read the paper")
	text := plain(w)
	for _, want := range []string{"watch the Go talk", "> read the paper", "plan for today [p]", "delete [d]"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	w.press(key("d"))
	if text := plain(w); !strings.Contains(text, "Delete this note?") {
		t.Fatalf("got:\n%s", text)
	}
	w.press(key("n"))
	if len(w.m.notes.notes) != 2 {
		t.Fatal("n should keep the note")
	}
	w.press(key("d"))
	w.run(w.press(key("y")))
	if notes := w.m.notes.notes; len(notes) != 1 || notes[0].Text != "watch the Go talk" {
		t.Fatalf("got %+v", notes)
	}
	// A note is not an item.
	w.press(key("esc"))
	if w.m.notes != nil || len(w.m.state.View.Items) != 0 {
		t.Fatal("the scratchpad should close and leave the day alone")
	}
}

// The input only exists after a or p, and is gone once the note is saved.
func TestTheInputPanelOnlyShowsWhileAddingAndKeysStayInTheFooter(t *testing.T) {
	w := openScratchpad(t)
	keep(w, "watch the Go talk")
	text := plain(w)
	for _, gone := range []string{"New note", "Kept", "Saved"} {
		if strings.Contains(text, gone) {
			t.Errorf("%q should not stay on screen:\n%s", gone, text)
		}
	}
	for _, want := range []string{"add [a]", "plan for today [p]", "delete [d]", "\n│                                                                              │\n│ Scratchpad"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	w.press(key("a"))
	if text := plain(w); !strings.Contains(text, "New note") || !strings.Contains(text, "save [enter]") {
		t.Fatalf("got:\n%s", text)
	}
	w.press(key("esc"))
	if text := plain(w); strings.Contains(text, "New note") {
		t.Fatalf("esc should close the input:\n%s", text)
	}
}

func TestTheScratchpadOffersQuitAndQuits(t *testing.T) {
	w := openScratchpad(t)
	if text := plain(w); !strings.Contains(text, "quit [q]") {
		t.Fatalf("got:\n%s", text)
	}
	keep(w, "a note")
	if text := plain(w); !strings.Contains(text, "back [esc]  quit [q]") {
		t.Fatalf("got:\n%s", text)
	}
	w.press(key("a"))
	if quits(w.press(key("q"))) || w.m.notes.input.value() != "q" {
		t.Fatal("q inside the input should type a q")
	}
	w.press(key("esc"))
	if !quits(w.press(key("q"))) {
		t.Fatal("q should quit")
	}
}

func TestLettersTypedIntoANoteDoNotTriggerKeys(t *testing.T) {
	w := openScratchpad(t)
	w.press(key("a"))
	w.press(typed("qdnoC")...)
	if w.m.notes == nil || w.m.notes.input.value() != "qdnoC" {
		t.Fatal("typing should go into the note")
	}
	w.press(key("esc"))
	if w.m.notes.mode != browsing {
		t.Fatal("esc should leave the input")
	}
}

func TestABadNoteStaysTypedWithItsProblem(t *testing.T) {
	w := openScratchpad(t)
	w.press(key("a"))
	w.run(w.press(key("enter")))
	if text := plain(w); !strings.Contains(text, "Notes are one line") || w.m.notes.mode != adding {
		t.Fatalf("got:\n%s", text)
	}
}

func TestPromotingANotePlansItForToday(t *testing.T) {
	w := openScratchpad(t)
	keep(w, "watch the Go talk")
	w.press(key("p"))
	w.press(typed("soon")...)
	w.run(w.press(key("enter")))
	if w.m.notes.mode != promoting || !strings.Contains(plain(w), "Invalid duration") {
		t.Fatalf("a bad duration should stay at the input:\n%s", plain(w))
	}
	for range 4 {
		w.press(key("backspace"))
	}
	w.press(typed("45m")...)
	w.run(w.press(key("enter")))
	if len(w.m.notes.notes) != 0 || w.m.notes.mode != browsing {
		t.Fatalf("the note should be gone: %+v", w.m.notes)
	}
	w.press(key("esc"))
	items := w.m.state.View.Items
	if len(items) != 1 || items[0].Title != "watch the Go talk" || items[0].DurationMinutes != 45 {
		t.Fatalf("got %+v", items)
	}
}

func TestTheScratchpadOpensOnAnyDay(t *testing.T) {
	w := openScratchpad(t)
	keep(w, "kept on today")
	w.press(key("esc"))
	w.m.date = "2026-11-10"
	w.run(w.m.read())
	w.run(w.press(key("n")))
	if text := plain(w); !strings.Contains(text, "kept on today") {
		t.Fatalf("got:\n%s", text)
	}
}
