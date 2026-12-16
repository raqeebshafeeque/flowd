package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNoteAddListAndDelete(t *testing.T) {
	s := newSession(t)
	if out := s.ok("note"); !strings.Contains(out, "scratchpad is empty") {
		t.Fatalf("got %q", out)
	}
	var added struct{ ID, Text string }
	if err := json.Unmarshal([]byte(s.ok("note", "add", "--json", "watch", "the", "Go", "talk")), &added); err != nil || added.Text != "watch the Go talk" || !strings.HasPrefix(added.ID, "nt_") {
		t.Fatalf("got %+v, %v", added, err)
	}
	if out := s.ok("note", "list"); !strings.Contains(out, added.ID+"  watch the Go talk") {
		t.Fatalf("got %q", out)
	}
	var listed []struct{ ID, Text, Created_At string }
	if err := json.Unmarshal([]byte(s.ok("note", "--json")), &listed); err != nil || len(listed) != 1 || listed[0].Created_At == "" {
		t.Fatalf("got %+v, %v", listed, err)
	}
	// A note does not show up as an item.
	if out := s.ok("list"); strings.Contains(out, "watch the Go talk") {
		t.Fatalf("a note is on the day: %q", out)
	}
	s.fails(2, "ERR_USAGE", "note", "delete", added.ID)
	s.ok("note", "delete", "--yes", added.ID)
	s.fails(1, "ERR_NOT_FOUND", "note", "delete", "--yes", added.ID)
	if out := s.ok("note"); !strings.Contains(out, "scratchpad is empty") {
		t.Fatalf("got %q", out)
	}
}

func TestNoteDeleteAsksAtATerminal(t *testing.T) {
	s := newSession(t)
	s.ok("note", "add", "keep me")
	id := strings.Fields(s.ok("note", "list"))[0]
	no, yes := "n\n", "y\n"
	s.answer = &no
	if out := s.ok("note", "delete", id); !strings.Contains(out, "Not deleted") {
		t.Fatalf("got %q", out)
	}
	s.answer = &yes
	if out := s.ok("note", "delete", id); !strings.Contains(out, "Deleted "+id) {
		t.Fatalf("got %q", out)
	}
}

func TestNotePromoteMakesTodaysItem(t *testing.T) {
	s := newSession(t)
	s.ok("note", "add", "watch the talk")
	id := strings.Fields(s.ok("note", "list"))[0]
	s.fails(2, "ERR_DURATION", "note", "promote", id, "soon")
	if out := s.ok("note", "promote", id, "45m"); !strings.Contains(out, "watch the talk") {
		t.Fatalf("got %q", out)
	}
	if out := s.ok("list"); !strings.Contains(out, "watch the talk") {
		t.Fatalf("not on the day: %q", out)
	}
	if out := s.ok("note"); !strings.Contains(out, "scratchpad is empty") {
		t.Fatalf("the note stayed: %q", out)
	}
	s.fails(1, "ERR_NOT_FOUND", "note", "promote", id, "30m")
}

func TestNoteArgumentsAreChecked(t *testing.T) {
	s := newSession(t)
	s.fails(2, "ERR_USAGE", "note", "dance")
	s.fails(2, "ERR_USAGE", "note", "add")
	s.fails(2, "ERR_USAGE", "note", "list", "extra")
	s.fails(2, "ERR_USAGE", "note", "delete")
	s.fails(2, "ERR_USAGE", "note", "promote", "nt_x")
	s.fails(2, "ERR_NOTE", "note", "add", strings.Repeat("a", 501))
}
