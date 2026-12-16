package planner

import (
	"context"
	"errors"
	"fmt"

	"github.com/raqeebshafeeque/flowd/internal/domain"
	"github.com/raqeebshafeeque/flowd/internal/store"
)

// Notes returns the scratchpad, oldest note first. The scratchpad belongs to
// no day, so nothing here depends on the date.
func (c Client) Notes(ctx context.Context) (notes []domain.Note, err error) {
	db, err := store.Open(ctx, c.Path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	return db.Notes(ctx)
}

// AddNote saves a line on the scratchpad.
func (c Client) AddNote(ctx context.Context, text string) (note domain.Note, err error) {
	note, err = domain.NewNote(text, c.now())
	if err != nil {
		return domain.Note{}, err
	}
	db, err := store.Open(ctx, c.Path)
	if err != nil {
		return domain.Note{}, err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	return note, db.AddNote(ctx, note)
}

// DeleteNote removes a note for good.
func (c Client) DeleteNote(ctx context.Context, id domain.ID) (err error) {
	db, err := store.Open(ctx, c.Path)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	return noteNotFound(id, db.DeleteNote(ctx, id))
}

// PromoteNote turns a note into an item planned for today, with the given
// Duration, and removes the note in the same save. The item follows the
// rules of any other new item: today must still be open and the Duration
// must fit in what is left of it. When either fails the note stays.
func (c Client) PromoteNote(ctx context.Context, id domain.ID, duration string) (result Result, err error) {
	s, err := c.open(ctx, Selection{})
	if err != nil {
		return Result{}, err
	}
	defer func() { err = errors.Join(err, s.db.Close()) }()
	if err := s.requirePlanning(); err != nil {
		return Result{}, err
	}
	note, err := s.db.Note(ctx, id)
	if err != nil {
		return Result{}, noteNotFound(id, err)
	}
	minutes, err := ParseDuration(duration)
	if err != nil {
		return Result{}, err
	}
	if err := s.fits(ctx, minutes, ""); err != nil {
		return Result{}, err
	}
	day := s.day
	var newDay *domain.Day
	if day.ID == "" {
		if day, err = domain.NewDay(day.Date, day.Timezone, s.now); err != nil {
			return Result{}, err
		}
		newDay = &day
	}
	item, err := domain.NewItem(day.ID, note.Title(), minutes, s.now)
	if err != nil {
		return Result{}, err
	}
	event := domain.Record(nil, item, s.now, s.now, domain.ReasonUser)
	s.day = day
	return s.persist(ctx, item, nil, func() error {
		return noteNotFound(id, s.db.PromoteNote(ctx, id, newDay, store.Change{Item: item, Event: event}))
	})
}

// ErrNoSuchNote means no note has the ID that was given.
var ErrNoSuchNote = errors.New("no such note")

func noteNotFound(id domain.ID, err error) error {
	if errors.Is(err, store.ErrNotFound) {
		return Refusal(fmt.Errorf("%w: %s", ErrNoSuchNote, id), "No such note", "Check the ID with flowd note list")
	}
	return err
}
