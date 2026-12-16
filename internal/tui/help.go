package tui

import "strings"

// Help is a page of every key, plus the full wording of the last error, which
// stays here after its popup has gone. j and k scroll it.

var helpSections = []struct {
	title string
	keys  [][2]string
}{
	{"Moving around", [][2]string{
		{"j / k", "Select the next or previous item"},
		{"enter / v", "Show or hide the selected item's details"},
		{"c", "Open the calendar to look at another day"},
		{"t", "Come back to today"},
		{"r", "Review the day on screen"},
		{".", "Show the rest of the keys in the footer, or hide them"},
		{"? ", "Open or close this help"},
		{"q", "Quit (Ctrl+C always quits)"},
	}},
	{"Recording work (today only)", [][2]string{
		{"space", "Start, pause, resume or reopen the selected item"},
		{"f", "Finish it for today"},
	}},
	{"Planning (today and later)", [][2]string{
		{"a", "Add an item"},
		{"e", "Edit the selected item"},
		{"d", "Delete the selected item, after asking"},
		{"o", "Put the day in the order you want, then save with enter"},
		{"C", "Carry incomplete items from the last 7 days"},
	}},
	{"The scratchpad (notes that belong to no day)", [][2]string{
		{"n", "Open the scratchpad from any day"},
		{"a", "Save a new line"},
		{"p", "Plan the selected note as an item for today, which removes the note"},
		{"d", "Delete the selected note, after asking"},
		{"esc", "Go back"},
		{"q", "Quit"},
	}},
	{"On a past day", [][2]string{
		{"f", "Mark an item done that you forgot to finish, in the last 7 days"},
	}},
	{"In a form", [][2]string{
		{"tab", "Move to the other field"},
		{"enter", "Move to the next field, and save from the last one"},
		{"esc", "Go back, asking first if something was typed"},
	}},
	{"In reorder mode", [][2]string{
		{"j / k", "Select the next or previous item"},
		{"J / K", "Move the selected item down or up"},
		{"enter", "Save the new order"},
		{"esc", "Leave, asking first if anything moved"},
	}},
	{"In the carry panel", [][2]string{
		{"j / k", "Select the next or previous item"},
		{"space", "Tick or clear the selected item"},
		{"a", "Tick them all, or clear them all"},
		{"enter", "Carry the ticked items"},
		{"esc", "Leave without carrying anything"},
	}},
	{"In the calendar", [][2]string{
		{"h / l", "Previous or next day"},
		{"j / k", "Next or previous week"},
		{"m", "Type a month number, 1 to 12"},
		{"y", "Type a year"},
		{"t", "Today"},
		{"enter", "Show the chosen day"},
	}},
}

func (m *model) toggleHelp() {
	m.help, m.helpOffset = !m.help, 0
}

func (m *model) helpKey(key string) {
	switch key {
	case "j", "down":
		m.helpOffset++
	case "k", "up":
		m.helpOffset = max(0, m.helpOffset-1)
	case "esc", "?":
		m.help = false
	}
}

// helpRows draws the whole page, before scrolling.
func (m *model) helpRows(width int) []string {
	var rows []string
	// One empty row above the first section and two between sections.
	section := func(title string) {
		if len(rows) > 0 {
			rows = append(rows, "")
		}
		rows = append(rows, "", " "+m.style.paint("heading", title), " "+m.style.paint("border", strings.Repeat("─", width-2)))
	}
	if m.lastError != nil {
		f := m.lastError
		section("Last error")
		rows = append(rows, " "+m.style.paint("error", f.Summary))
		for _, line := range wrap(f.Hint, width-2) {
			if line != "" {
				rows = append(rows, " "+line)
			}
		}
	}
	for _, s := range helpSections {
		section(s.title)
		for _, k := range s.keys {
			rows = append(rows, " "+fit(k[0], 13)+k[1])
		}
	}
	return rows
}

func (m *model) helpBody(width, height int) []string {
	rows := m.helpRows(width)
	m.helpOffset = min(max(m.helpOffset, 0), max(0, len(rows)-height))
	return pad(rows[m.helpOffset:], height)
}
