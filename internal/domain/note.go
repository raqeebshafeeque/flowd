package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxNoteLength is the most characters a note can hold.
const MaxNoteLength = 500

// ErrInvalidNote marks note text that is empty, too long, on more than one
// line, or unsafe to show.
var ErrInvalidNote = errors.New("invalid note")

// Note is a line kept on the scratchpad. It belongs to no day and never
// changes once saved: it is added, read, deleted or turned into an item.
type Note struct {
	ID        ID
	Text      string
	CreatedAt time.Time
}

// ValidateNote checks note text: one line of 1 to MaxNoteLength visible
// characters, with no hidden or direction-changing ones.
func ValidateNote(text string) error {
	if !utf8.ValidString(text) || strings.TrimSpace(text) == "" || strings.ContainsAny(text, "\r\n") {
		return fmt.Errorf("%w: use one line of 1 to %d characters", ErrInvalidNote, MaxNoteLength)
	}
	if utf8.RuneCountInString(strings.TrimSpace(text)) > MaxNoteLength {
		return fmt.Errorf("%w: use one line of 1 to %d characters", ErrInvalidNote, MaxNoteLength)
	}
	if problem := CheckText(text); problem != nil {
		return fmt.Errorf("%w: %w", ErrInvalidNote, problem)
	}
	return nil
}

// NewNote makes a note from text, trimming the spaces around it.
func NewNote(text string, now time.Time) (Note, error) {
	text = strings.TrimSpace(text)
	if err := ValidateNote(text); err != nil {
		return Note{}, err
	}
	if !ValidInstant(now) {
		return Note{}, fmt.Errorf("%w: invalid creation time", ErrInvalidEvidence)
	}
	return Note{ID: NewID("nt"), Text: text, CreatedAt: Capture(now)}, nil
}

// Title is the note's text as an item title: the whole text when it fits,
// otherwise its start ending in an ellipsis.
func (n Note) Title() string {
	runes := []rune(n.Text)
	if len(runes) <= MaxTitleLength {
		return n.Text
	}
	return strings.TrimSpace(string(runes[:MaxTitleLength-1])) + "…"
}
