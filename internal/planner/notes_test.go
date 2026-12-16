package planner

import (
	"errors"
	"strings"
	"testing"
)

func TestNotesAreAddedListedAndDeleted(t *testing.T) {
	f := newFixture(t)
	a, err := f.client.AddNote(ctx, "  watch the talk  ")
	if err != nil || a.Text != "watch the talk" {
		t.Fatalf("got %+v, %v", a, err)
	}
	f.at("09:05:00")
	if _, err := f.client.AddNote(ctx, "read the paper"); err != nil {
		t.Fatal(err)
	}
	notes, err := f.client.Notes(ctx)
	if err != nil || len(notes) != 2 || notes[0].ID != a.ID {
		t.Fatalf("got %+v, %v", notes, err)
	}
	if state := f.read(Selection{}); state.Day.ID != "" {
		t.Fatal("a note created a day")
	}
	if err := f.client.DeleteNote(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	err = f.client.DeleteNote(ctx, a.ID)
	if !errors.Is(err, ErrNoSuchNote) || Describe(err).Summary != "No such note" {
		t.Fatalf("got %v", err)
	}
}

func TestBadNotesAreRefused(t *testing.T) {
	f := newFixture(t)
	for _, text := range []string{"", "two\nlines", strings.Repeat("a", 501), "hidden\u202etext"} {
		err := func() error { _, err := f.client.AddNote(ctx, text); return err }()
		if err == nil || Describe(err).Code != "ERR_NOTE" {
			t.Errorf("%q: got %v", text, err)
		}
	}
	if notes, _ := f.client.Notes(ctx); len(notes) != 0 {
		t.Fatalf("got %+v", notes)
	}
}

func TestPromotingANoteMakesTodaysItem(t *testing.T) {
	f := newFixture(t)
	n, _ := f.client.AddNote(ctx, "watch the talk")
	r, err := f.client.PromoteNote(ctx, n.ID, "45m")
	if err != nil || r.Outcome != Confirmed || r.Item.Title != "watch the talk" || r.Item.DurationMinutes != 45 {
		t.Fatalf("got %+v, %v", r, err)
	}
	if notes, _ := f.client.Notes(ctx); len(notes) != 0 {
		t.Fatalf("the note stayed: %+v", notes)
	}
	if state := f.read(Selection{}); len(state.View.Items) != 1 {
		t.Fatalf("got %+v", state.View.Items)
	}
}

// A promotion the rules refuse leaves the note where it was.
func TestARefusedPromotionKeepsTheNote(t *testing.T) {
	f := newFixture(t)
	n, _ := f.client.AddNote(ctx, "watch the talk")
	for name, duration := range map[string]string{"bad": "soon", "too long": "99h"} {
		if _, err := f.client.PromoteNote(ctx, n.ID, duration); err == nil {
			t.Errorf("%s: expected a refusal", name)
		}
	}
	if _, err := f.client.PromoteNote(ctx, "nt_missing", "30m"); !errors.Is(err, ErrNoSuchNote) {
		t.Fatalf("got %v", err)
	}
	if notes, _ := f.client.Notes(ctx); len(notes) != 1 {
		t.Fatalf("the note was lost: %+v", notes)
	}
	if state := f.read(Selection{}); state.Day.ID != "" {
		t.Fatal("a refused promotion created a day")
	}
}
