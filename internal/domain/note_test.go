package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNotesHoldOneVisibleLine(t *testing.T) {
	good := []string{"watch https://example.com/talk later", strings.Repeat("a", MaxNoteLength), "  spaced  "}
	for _, text := range good {
		if err := ValidateNote(text); err != nil {
			t.Errorf("%q: %v", text, err)
		}
	}
	bad := []string{"", "   ", "two\nlines", "a\rb", strings.Repeat("a", MaxNoteLength+1), "hidden\u202etext", "bad\xffbytes"}
	for _, text := range bad {
		if err := ValidateNote(text); !errors.Is(err, ErrInvalidNote) {
			t.Errorf("%q: got %v", text, err)
		}
	}
}

func TestNewNoteTrimsAndLabels(t *testing.T) {
	n, err := NewNote("  read later  ", time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC))
	if err != nil || n.Text != "read later" || !strings.HasPrefix(string(n.ID), "nt_") {
		t.Fatalf("got %+v, %v", n, err)
	}
	if _, err := NewNote("", time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC)); !errors.Is(err, ErrInvalidNote) {
		t.Fatalf("got %v", err)
	}
}

func TestANoteBecomesAValidTitle(t *testing.T) {
	long, _ := NewNote(strings.Repeat("word ", 60), time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC))
	title := long.Title()
	if err := ValidateTitle(title); err != nil || !strings.HasSuffix(title, "…") {
		t.Fatalf("%q: %v", title, err)
	}
	short, _ := NewNote("short", time.Date(2026, 11, 17, 8, 0, 0, 0, time.UTC))
	if short.Title() != "short" {
		t.Fatalf("got %q", short.Title())
	}
}
