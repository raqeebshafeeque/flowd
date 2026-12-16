package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/raqeebshafeeque/flowd/internal/domain"
	"github.com/raqeebshafeeque/flowd/internal/planner"
	"github.com/raqeebshafeeque/flowd/internal/store"
)

// noteActions are what flowd note can do. With none given it lists.
var noteActions = []string{"add", "list", "delete", "promote"}

// checkNote reads the arguments of flowd note.
func checkNote(args []string) error {
	if len(args) == 0 {
		return nil
	}
	action, rest := args[0], args[1:]
	if !slices.Contains(noteActions, action) {
		return planner.InputError(nil, "There is no note command called "+action, "Use flowd note add, list, delete or promote")
	}
	switch action {
	case "add":
		if len(rest) == 0 {
			return planner.InputError(nil, "Note add needs the text to save", `For example: flowd note add "Watch the Go talk"`)
		}
	case "list":
		if len(rest) != 0 {
			return planner.InputError(nil, "Note list takes no arguments", "")
		}
	case "delete":
		if len(rest) != 1 {
			return planner.InputError(nil, "Note delete takes the ID of one note", "Find the ID with flowd note list")
		}
	case "promote":
		if len(rest) != 2 {
			return planner.InputError(nil, "Note promote needs a note ID and a duration", "For example: flowd note promote nt_01JD... 30m")
		}
	}
	return nil
}

// note runs flowd note: the scratchpad of lines that belong to no day.
func note(ctx context.Context, out io.Writer, o options, client planner.Client, env Env) error {
	action, rest := "list", []string(nil)
	if len(o.args) > 0 {
		action, rest = o.args[0], o.args[1:]
	}
	switch action {
	case "add":
		n, err := client.AddNote(ctx, strings.Join(rest, " "))
		if err != nil {
			return err
		}
		if o.json {
			return writeJSON(out, noteJSON(n))
		}
		_, err = fmt.Fprintf(out, "Saved %s\n", n.ID)
		return err
	case "delete":
		return deleteNote(ctx, out, o, client, env, domain.ID(rest[0]))
	case "promote":
		r, err := client.PromoteNote(ctx, domain.ID(rest[0]), rest[1])
		return finish(out, o, r, err)
	}
	notes, err := client.Notes(ctx)
	if err != nil {
		return err
	}
	if o.json {
		list := make([]noteView, len(notes))
		for i, n := range notes {
			list[i] = noteJSON(n)
		}
		return writeJSON(out, list)
	}
	if len(notes) == 0 {
		_, err := fmt.Fprintln(out, "The scratchpad is empty. Save something with: flowd note add \"Watch the Go talk\"")
		return err
	}
	for _, n := range notes {
		if _, err := fmt.Fprintf(out, "%s  %s\n", n.ID, n.Text); err != nil {
			return err
		}
	}
	return nil
}

func deleteNote(ctx context.Context, out io.Writer, o options, client planner.Client, env Env, id domain.ID) error {
	if !o.yes && (o.json || !env.Interactive) {
		return planner.InputError(nil, "Deleting needs confirmation", "Add --yes to delete without being asked")
	}
	if !o.yes {
		notes, err := client.Notes(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(notes, func(n domain.Note) bool { return n.ID == id })
		if i < 0 {
			return planner.Refusal(store.ErrNotFound, "No note "+string(id), "Find the ID with flowd note list")
		}
		if !confirm(out, env.In, notes[i].Text) {
			_, err := fmt.Fprintln(out, "Not deleted")
			return err
		}
	}
	if err := client.DeleteNote(ctx, id); err != nil {
		return err
	}
	if o.json {
		return writeJSON(out, map[string]string{"deleted": string(id)})
	}
	_, err := fmt.Fprintln(out, "Deleted", id)
	return err
}

// noteView is a note as JSON.
type noteView struct {
	ID        domain.ID `json:"id"`
	Text      string    `json:"text"`
	CreatedAt string    `json:"created_at"`
}

func noteJSON(n domain.Note) noteView {
	return noteView{n.ID, n.Text, n.CreatedAt.UTC().Format(time.RFC3339)}
}
