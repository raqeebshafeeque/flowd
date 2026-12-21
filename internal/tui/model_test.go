package tui

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/raqeebshafeeque/flowd/internal/domain"
	"github.com/raqeebshafeeque/flowd/internal/planner"
)

// workspace is a model on a fresh database with a clock the test controls.
type workspace struct {
	t      *testing.T
	m      *model
	client planner.Client
	now    time.Time
}

func newWorkspace(t *testing.T) *workspace {
	w := &workspace{t: t, now: time.Date(2026, 11, 17, 9, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.client = planner.Client{Path: filepath.Join(t.TempDir(), "flowd.sqlite"), Now: clock, Zone: time.UTC}
	w.m = newModel(context.Background(), w.client, time.UTC, clock, true)
	w.m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return w
}

// add plans an item through the planner, the way the CLI would.
func (w *workspace) add(title, duration string) domain.ID {
	w.t.Helper()
	r, err := w.client.Do(context.Background(), planner.Intent{Operation: planner.Add, Title: &title, Duration: &duration})
	if err != nil {
		w.t.Fatal(err)
	}
	return r.Item.ID
}

func (w *workspace) act(op planner.Operation, id domain.ID) {
	w.t.Helper()
	state, err := w.client.Read(context.Background(), planner.Selection{})
	if err != nil {
		w.t.Fatal(err)
	}
	if _, err := w.client.Do(context.Background(), planner.Intent{Operation: op, ItemID: id, Revision: state.Revisions[id]}); err != nil {
		w.t.Fatal(err)
	}
}

// refresh runs one background read and hands the result to the model.
func (w *workspace) refresh() {
	w.m.Update(w.m.read()())
}

func (w *workspace) press(keys ...tea.KeyPressMsg) tea.Cmd {
	var cmd tea.Cmd
	for _, k := range keys {
		_, cmd = w.m.Update(k)
	}
	return cmd
}

func key(text string) tea.KeyPressMsg {
	switch text {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "home":
		return tea.KeyPressMsg{Code: tea.KeyHome}
	case "delete":
		return tea.KeyPressMsg{Code: tea.KeyDelete}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: rune(text[0]), Text: text}
}

func quits(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestSelectionMovesWithinTheList(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	w.refresh()
	if w.m.selected != a {
		t.Fatal("the first item should be selected when the day loads")
	}
	w.press(key("j"))
	if w.m.selected != b {
		t.Fatal("j should select the next item")
	}
	w.press(key("down"), key("j"), key("j"))
	if w.m.selected != b {
		t.Fatal("moving past the end should stay on the last item")
	}
	w.press(key("k"), key("k"))
	if w.m.selected != a {
		t.Fatal("moving past the start should stay on the first item")
	}
}

func TestTheDayOpensOnTheRunningItem(t *testing.T) {
	w := newWorkspace(t)
	a, _, c := w.add("A", "1h"), w.add("B", "1h"), w.add("C", "1h")
	w.act(planner.Start, a)
	w.act(planner.Finish, a)
	w.act(planner.Start, c)
	w.refresh()
	if w.m.selected != c {
		t.Fatal("the running item should be selected when the day loads")
	}
}

func TestTheDayOpensOnTheRunningItemBeforeAPausedOne(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	w.act(planner.Start, a)
	w.act(planner.Pause, a)
	w.act(planner.Start, b)
	w.refresh()
	if w.m.selected != b {
		t.Fatal("the running item should be selected before a paused one")
	}
}

func TestTheDayOpensOnAPausedItemBeforeATodoOne(t *testing.T) {
	w := newWorkspace(t)
	a, _, c := w.add("A", "1h"), w.add("B", "1h"), w.add("C", "1h")
	w.act(planner.Start, a)
	w.act(planner.Finish, a)
	w.act(planner.Start, c)
	w.act(planner.Pause, c)
	w.refresh()
	if w.m.selected != c {
		t.Fatal("the paused item should be selected before the next todo one")
	}
}

func TestTheDayOpensOnTheItemPausedLast(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	for _, id := range []domain.ID{b, a, b} {
		w.act(planner.Start, id)
		w.act(planner.Pause, id)
	}
	w.refresh()
	if w.m.selected != b {
		t.Fatal("the item paused last should be selected")
	}
}

func TestTheDayOpensAfterTheLastDoneItem(t *testing.T) {
	w := newWorkspace(t)
	a, _, c, d := w.add("A", "1h"), w.add("B", "1h"), w.add("C", "1h"), w.add("D", "1h")
	for _, id := range []domain.ID{a, c} {
		w.act(planner.Start, id)
		w.act(planner.Finish, id)
	}
	w.refresh()
	if w.m.selected != d {
		t.Fatal("the item after the last done one should be selected when the day loads")
	}
}

func TestADayAllDoneOpensOnTheFirstItem(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	for _, id := range []domain.ID{a, b} {
		w.act(planner.Start, id)
		w.act(planner.Finish, id)
	}
	w.refresh()
	if w.m.selected != a {
		t.Fatal("the first item should be selected when every item is done")
	}
}

func TestTheSelectionStaysPutWhenWorkStarts(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	w.refresh()
	w.act(planner.Start, b)
	w.refresh()
	if w.m.selected != a {
		t.Fatal("a later read should not move the selection to the running item")
	}
}

func TestSelectionFollowsTheItemWhenTheOrderChanges(t *testing.T) {
	w := newWorkspace(t)
	a, b := w.add("A", "1h"), w.add("B", "1h")
	w.refresh()
	w.press(key("j")) // select B
	if _, err := w.client.Do(context.Background(), planner.Intent{Operation: planner.Reorder, Order: []domain.ID{b, a}}); err != nil {
		t.Fatal(err)
	}
	w.refresh()
	if w.m.selected != b || w.m.index() != 0 {
		t.Fatalf("selection lost B: %v at %d", w.m.selected, w.m.index())
	}
}

func TestSelectionStaysInPlaceWhenTheItemDisappears(t *testing.T) {
	w := newWorkspace(t)
	w.add("A", "1h")
	b := w.add("B", "1h")
	c := w.add("C", "1h")
	w.refresh()
	w.press(key("j")) // select B
	w.act(planner.Delete, b)
	w.refresh()
	if w.m.selected != c {
		t.Fatal("the next item should be selected after B was deleted")
	}
}

func TestDetailsOpenAndClose(t *testing.T) {
	w := newWorkspace(t)
	w.press(key("enter"))
	if w.m.details {
		t.Fatal("details cannot open without a selected item")
	}
	w.add("Study", "1h")
	w.refresh()
	w.press(key("enter"))
	if !w.m.details {
		t.Fatal("enter should open details")
	}
	w.press(key("esc"))
	if w.m.details {
		t.Fatal("esc should close details")
	}
	w.press(key("v"), key("v"))
	if w.m.details {
		t.Fatal("v should toggle details")
	}
}

func TestQuit(t *testing.T) {
	w := newWorkspace(t)
	if !quits(w.press(key("q"))) || !quits(w.press(key("ctrl+c"))) {
		t.Fatal("q and ctrl+c should quit")
	}
}

func TestASmallWindowIgnoresEveryKeyButCtrlC(t *testing.T) {
	w := newWorkspace(t)
	w.add("Study", "1h")
	w.refresh()
	w.m.Update(tea.WindowSizeMsg{Width: 79, Height: 30})
	if quits(w.press(key("q"))) {
		t.Fatal("q must do nothing while the window is too small")
	}
	before := w.m.selected
	w.press(key("j"), key("enter"))
	if w.m.selected != before || w.m.details {
		t.Fatal("keys changed the hidden workspace")
	}
	if !quits(w.press(key("ctrl+c"))) {
		t.Fatal("ctrl+c must always quit")
	}
}

func TestTicksRefreshFromStorage(t *testing.T) {
	w := newWorkspace(t)
	w.refresh()
	w.add("Added elsewhere", "1h")
	_, cmd := w.m.Update(tickMsg{})
	if cmd == nil {
		t.Fatal("a tick must schedule a read and the next tick")
	}
	w.refresh()
	if len(w.m.state.View.Items) != 1 {
		t.Fatal("an item added by another process was not picked up")
	}
}

func TestAFailedReadKeepsTheLastGoodDay(t *testing.T) {
	w := newWorkspace(t)
	w.add("Study", "1h")
	w.refresh()
	w.m.Update(stateMsg{err: context.DeadlineExceeded})
	if w.m.err == nil || len(w.m.state.View.Items) != 1 {
		t.Fatal("the last good day must stay visible with the error")
	}
	w.refresh()
	if w.m.err != nil {
		t.Fatal("a good read must clear the error")
	}
}

func TestIdleTicksDoNotReadAnUnchangedFile(t *testing.T) {
	w := newWorkspace(t)
	w.add("Study", "1h")
	w.refresh()
	for i := 0; i < 5; i++ {
		w.now = w.now.Add(time.Second)
		if w.m.readDue() {
			t.Fatalf("tick %d wanted to read an unchanged file", i)
		}
	}
	w.add("Added from the command line", "30m")
	if !w.m.readDue() {
		t.Fatal("a change from outside must be read on the next tick")
	}
}

func TestTheWorkspaceStillReadsEveryThirtySeconds(t *testing.T) {
	w := newWorkspace(t)
	w.add("Study", "1h")
	w.refresh()
	w.now = w.now.Add(29 * time.Second)
	if w.m.readDue() {
		t.Fatal("too early")
	}
	w.now = w.now.Add(time.Second)
	if !w.m.readDue() {
		t.Fatal("the safety read did not come after thirty seconds")
	}
}

func TestRunningWorkKeepsCountingWithoutReads(t *testing.T) {
	w := newWorkspace(t)
	id := w.add("Study", "1h")
	w.act(planner.Start, id)
	w.refresh()
	w.now = w.now.Add(20 * time.Second)
	if _, cmd := w.m.Update(tickMsg{}); cmd == nil {
		t.Fatal("the tick must schedule the next one")
	}
	if got := w.m.state.View.Items[0].WorkNS; got != int64(20*time.Second) {
		t.Fatalf("work is %v, want 20s without reading", time.Duration(got))
	}
}

func TestMidnightMovesTheWorkspaceToTheNewDay(t *testing.T) {
	w := newWorkspace(t)
	w.add("Today", "1h")
	w.refresh()
	w.now = time.Date(2026, 11, 18, 0, 0, 5, 0, time.UTC)
	if !w.m.readDue() {
		t.Fatal("the day changed, so the workspace must read")
	}
	w.refresh()
	if w.m.state.Day.Date != "2026-11-18" || len(w.m.state.View.Items) != 0 {
		t.Fatalf("still showing %s", w.m.state.Day.Date)
	}
}
