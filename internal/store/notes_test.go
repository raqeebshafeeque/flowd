package store

import (
	"errors"
	"testing"

	"github.com/raqeebshafeeque/flowd/internal/domain"
)

func newNote(t *testing.T, text, at string) domain.Note {
	t.Helper()
	n, err := domain.NewNote(text, clock(at))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestNotesAreKeptOldestFirstAndDeleted(t *testing.T) {
	s := openTest(t)
	first, second := newNote(t, "watch the talk", "08:00:00"), newNote(t, "read the paper", "08:05:00")
	for _, n := range []domain.Note{second, first} {
		if err := s.AddNote(ctx, n); err != nil {
			t.Fatal(err)
		}
	}
	notes, err := s.Notes(ctx)
	if err != nil || len(notes) != 2 || notes[0].ID != first.ID || notes[1].Text != "read the paper" {
		t.Fatalf("got %+v, %v", notes, err)
	}
	if got, err := s.Note(ctx, first.ID); err != nil || got.Text != first.Text || !got.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := s.DeleteNote(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteNote(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if _, err := s.Note(ctx, first.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if notes, _ := s.Notes(ctx); len(notes) != 1 {
		t.Fatalf("got %+v", notes)
	}
}

func TestPromotingANoteCreatesTheItemAndRemovesTheNote(t *testing.T) {
	s := openTest(t)
	day, _ := createTestItem(t, s)
	n := newNote(t, "watch the talk", "08:00:00")
	if err := s.AddNote(ctx, n); err != nil {
		t.Fatal(err)
	}
	item, err := domain.NewItem(day.ID, n.Title(), 30, clock("08:10:00"))
	if err != nil {
		t.Fatal(err)
	}
	change := Change{Item: item, Event: domain.Record(nil, item, item.CreatedAt, item.CreatedAt, domain.ReasonUser)}
	if err := s.PromoteNote(ctx, n.ID, nil, change); err != nil {
		t.Fatal(err)
	}
	if notes, _ := s.Notes(ctx); len(notes) != 0 {
		t.Fatalf("the note is still there: %+v", notes)
	}
	if got, err := s.Item(ctx, item.ID); err != nil || got.Title != "watch the talk" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

// A promotion that fails leaves the note where it was.
func TestAFailedPromotionKeepsTheNote(t *testing.T) {
	s := openTest(t)
	day, first := createTestItem(t, s)
	n := newNote(t, "watch the talk", "08:00:00")
	if err := s.AddNote(ctx, n); err != nil {
		t.Fatal(err)
	}
	item, _ := domain.NewItem(day.ID, "x", 30, clock("08:10:00"))
	item.ID = first.ID // a duplicate ID makes the insert fail after the note was deleted
	change := Change{Item: item, Event: domain.Record(nil, item, item.CreatedAt, item.CreatedAt, domain.ReasonUser)}
	if err := s.PromoteNote(ctx, n.ID, nil, change); err == nil {
		t.Fatal("expected the promotion to fail")
	}
	if notes, _ := s.Notes(ctx); len(notes) != 1 {
		t.Fatalf("the note was lost: %+v", notes)
	}
	if err := s.PromoteNote(ctx, "nt_missing", nil, change); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}
