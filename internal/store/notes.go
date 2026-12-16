package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/raqeebshafeeque/flowd/internal/domain"
)

const noteColumns = "id,text,created_at"

// Notes returns every note on the scratchpad, oldest first.
func (s *Store) Notes(ctx context.Context) ([]domain.Note, error) {
	notes, err := readNotes(ctx, s.db)
	return notes, classify(err)
}

// Note returns one note, or ErrNotFound.
func (s *Store) Note(ctx context.Context, id domain.ID) (domain.Note, error) {
	note, err := scanNote(s.db.QueryRowContext(ctx, "SELECT "+noteColumns+" FROM notes WHERE id=?", id))
	return note, classify(err)
}

// AddNote saves a new note.
func (s *Store) AddNote(ctx context.Context, note domain.Note) error {
	return s.transact(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO notes("+noteColumns+") VALUES(?,?,?)", note.ID, note.Text, instant(note.CreatedAt))
		return err
	})
}

// DeleteNote removes a note, or returns ErrNotFound when there is none.
func (s *Store) DeleteNote(ctx context.Context, id domain.ID) error {
	return s.transact(ctx, func(tx *sql.Tx) error { return deleteNote(ctx, tx, id) })
}

// PromoteNote turns a note into a planned item: it creates the item, and its
// day when newDay is not nil, and removes the note, all in one transaction,
// so the note is never lost without the item and never kept beside it.
func (s *Store) PromoteNote(ctx context.Context, id domain.ID, newDay *domain.Day, item Change) error {
	if item.Event.Before != nil || item.Event.Seq != 0 || !domain.Same(item.Item, item.Event.After) || (newDay != nil && newDay.ID != item.Item.DayID) {
		return ErrInvalidSave
	}
	return s.transact(ctx, func(tx *sql.Tx) error {
		if err := deleteNote(ctx, tx, id); err != nil {
			return err
		}
		return create(ctx, tx, newDay, []Change{item})
	})
}

func deleteNote(ctx context.Context, tx *sql.Tx, id domain.ID) error {
	result, err := tx.ExecContext(ctx, "DELETE FROM notes WHERE id=?", id)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

func readNotes(ctx context.Context, q querier) ([]domain.Note, error) {
	rows, err := q.QueryContext(ctx, "SELECT "+noteColumns+" FROM notes ORDER BY created_at, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []domain.Note{}
	for rows.Next() {
		note, err := scanNote(rows)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
}

func scanNote(row interface{ Scan(...any) error }) (domain.Note, error) {
	var note domain.Note
	var created string
	if err := row.Scan(&note.ID, &note.Text, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Note{}, ErrNotFound
		}
		return domain.Note{}, err
	}
	var err error
	note.CreatedAt, err = parseInstant(created)
	return note, err
}
