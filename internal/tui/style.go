package tui

import (
	"strings"

	"github.com/raqeebshafeeque/flowd/internal/domain"
)

// style turns a role into terminal colors. With NO_COLOR every role is
// plain text, and the meaning is always carried by words and markers too.
// light is set when the terminal reports a light background.
type style struct{ noColor, light bool }

const reset = "\x1b[m"

var roles = map[string]string{
	"brand":    "\x1b[36m", // teal
	"heading":  "\x1b[36m",
	"muted":    "\x1b[2m",
	"selected": "\x1b[36m", // teal, like the brand: whatever is active
	"error":    "\x1b[31m",
	"border":   "\x1b[2m",
}

var statusColors = map[domain.Status]string{
	domain.Todo:       "",
	domain.InProgress: "\x1b[34m", // blue: being worked on
	domain.Paused:     "\x1b[33m", // yellow: waiting
	domain.Done:       "\x1b[32m", // green: finished
	domain.Incomplete: "\x1b[2;31m",
}

func (s style) paint(role, text string) string {
	return s.wrap(roles[role], text)
}

func (s style) status(status domain.Status, text string) string {
	return s.wrap(statusColors[status], text)
}

// Bands are the backgrounds behind the selected row: a gray a step away from
// the terminal's own background, so the row stands out across the full
// width without hiding the colors on it.
const (
	darkBand  = "\x1b[48;5;236m"
	lightBand = "\x1b[48;5;254m"
)

// band lays a background under a whole row, starting it again after every
// reset inside the row so colored words keep it.
func (s style) band(row string) string {
	if s.noColor || row == "" {
		return row
	}
	code := darkBand
	if s.light {
		code = lightBand
	}
	return code + strings.ReplaceAll(row, reset, reset+code) + reset
}

func (s style) wrap(code, text string) string {
	if s.noColor || code == "" || text == "" {
		return text
	}
	return code + text + reset
}
