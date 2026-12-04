package ui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/saBIT-0/PortWarden/internal/scanner"
)

type killRecorder struct {
	calls int
	pid   int
	force bool
	err   error
}

func (k *killRecorder) kill(_ context.Context, pid int, force bool) error {
	k.calls++
	k.pid = pid
	k.force = force
	return k.err
}

func entryNamed(port, pid int, name, command string) scanner.Entry {
	return scanner.Entry{
		Port:        port,
		Protocol:    "tcp",
		PID:         pid,
		Name:        name,
		MemoryMB:    1.5,
		MemoryKnown: true,
		Command:     command,
		Cwd:         "/srv/app",
	}
}

func entry(port, pid int) scanner.Entry {
	return entryNamed(port, pid, "proc", "cmd")
}

func fakeScan(entries []scanner.Entry, err error) ScanFunc {
	return func(context.Context) ([]scanner.Entry, error) {
		return entries, err
	}
}

func loaded(t *testing.T, entries ...scanner.Entry) (Model, *killRecorder) {
	t.Helper()
	rec := &killRecorder{}
	m := New(fakeScan(entries, nil), rec.kill)
	m, _ = update(t, m, scanMsg{entries: entries})
	return m, rec
}

func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	model, ok := next.(Model)
	if !ok {
		t.Fatalf("Update returned %T, expected Model", next)
	}
	return model, cmd
}

func runes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func typeText(t *testing.T, m Model, s string) Model {
	t.Helper()
	for _, r := range s {
		m, _ = update(t, m, runes(string(r)))
	}
	return m
}

func TestInitRunsPeriodicScan(t *testing.T) {
	m := New(fakeScan([]scanner.Entry{entry(80, 1)}, nil), nil)
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("Init returned no command")
	}
	msg, ok := cmd().(scanMsg)
	if !ok {
		t.Fatal("Init command did not produce scanMsg")
	}
	if len(msg.entries) != 1 || !msg.periodic {
		t.Errorf("unexpected scan message: %+v", msg)
	}
}

func TestPeriodicScanSchedulesTick(t *testing.T) {
	m := New(nil, nil)
	m, cmd := update(t, m, scanMsg{entries: []scanner.Entry{entry(80, 1), entry(443, 2)}, periodic: true})
	if got := len(m.table.Rows()); got != 2 {
		t.Fatalf("expected 2 rows, got %d", got)
	}
	if cmd == nil {
		t.Error("expected tick command after periodic scan")
	}
}

func TestManualScanDoesNotScheduleTick(t *testing.T) {
	m := New(nil, nil)
	_, cmd := update(t, m, scanMsg{entries: []scanner.Entry{entry(80, 1)}})
	if cmd != nil {
		t.Error("manual scan must not schedule another tick")
	}
}

func TestTickTriggersPeriodicScan(t *testing.T) {
	m := New(fakeScan(nil, nil), nil)
	_, cmd := update(t, m, tickMsg{})
	if cmd == nil {
		t.Fatal("tick returned no command")
	}
	msg, ok := cmd().(scanMsg)
	if !ok || !msg.periodic {
		t.Errorf("tick command should produce periodic scanMsg, got %+v", msg)
	}
}

func TestRefreshKeepsCursorOnSameRow(t *testing.T) {
	a, b, c := entry(80, 1), entry(443, 2), entry(8080, 3)
	m, _ := loaded(t, a, b, c)
	m, _ = update(t, m, runes("j"))
	if m.table.Cursor() != 1 {
		t.Fatalf("expected cursor 1, got %d", m.table.Cursor())
	}

	m, _ = update(t, m, scanMsg{entries: []scanner.Entry{entry(22, 9), a, b, c}})
	if m.table.Cursor() != 2 {
		t.Errorf("expected cursor to follow row to index 2, got %d", m.table.Cursor())
	}
	if got := m.table.SelectedRow()[0]; got != "443" {
		t.Errorf("expected selected port 443, got %s", got)
	}
}

func TestRefreshClampsCursorWhenRowDisappears(t *testing.T) {
	a, b, c := entry(80, 1), entry(443, 2), entry(8080, 3)
	m, _ := loaded(t, a, b, c)
	m, _ = update(t, m, runes("j"))
	m, _ = update(t, m, runes("j"))

	m, _ = update(t, m, scanMsg{entries: []scanner.Entry{a}})
	if m.table.Cursor() != 0 {
		t.Errorf("expected cursor clamped to 0, got %d", m.table.Cursor())
	}
}

func TestScanErrorKeepsPreviousRows(t *testing.T) {
	m, _ := loaded(t, entry(80, 1))
	m, cmd := update(t, m, scanMsg{err: errors.New("boom"), periodic: true})
	if m.err == nil {
		t.Error("expected error to be stored")
	}
	if got := len(m.table.Rows()); got != 1 {
		t.Errorf("expected previous rows kept, got %d", got)
	}
	if cmd == nil {
		t.Error("expected tick to continue after error")
	}
}

func TestUnknownValuesRenderAsNA(t *testing.T) {
	rows := buildRows([]scanner.Entry{{Port: 80, Protocol: "tcp", Name: scanner.NotAvailable}})
	if rows[0][2] != scanner.NotAvailable || rows[0][4] != scanner.NotAvailable {
		t.Errorf("expected N/A for pid and memory, got %v", rows[0])
	}
}

func TestDetailBoxShowsSelectedCommandAndCwd(t *testing.T) {
	m, _ := loaded(t,
		entryNamed(3000, 1, "node", "node server.js --port 3000"),
		entryNamed(5432, 2, "postgres", "postgres -D /var/lib/data"),
	)
	view := m.View()
	if !strings.Contains(view, "node server.js --port 3000") || !strings.Contains(view, "/srv/app") {
		t.Errorf("detail box missing first row details:\n%s", view)
	}

	m, _ = update(t, m, runes("j"))
	if !strings.Contains(m.View(), "postgres -D /var/lib/data") {
		t.Error("detail box did not follow the cursor")
	}
}

func TestFilterNarrowsRowsLive(t *testing.T) {
	m, _ := loaded(t,
		entryNamed(3000, 1, "node", "node server.js"),
		entryNamed(5432, 2, "postgres", "postgres -D /data"),
		entryNamed(6379, 3, "redis", "redis-server"),
	)

	m, _ = update(t, m, runes("/"))
	if !m.filtering {
		t.Fatal("expected filtering mode after /")
	}

	cases := map[string]int{"post": 1, "6379": 1, "server": 2, "NODE": 1, "zzz": 0}
	for query, want := range cases {
		m.filterInput.SetValue(query)
		m.rebuild()
		if len(m.visible) != want {
			t.Errorf("filter %q: expected %d rows, got %d", query, want, len(m.visible))
		}
	}
}

func TestTypingUpdatesFilter(t *testing.T) {
	m, _ := loaded(t,
		entryNamed(3000, 1, "node", "node server.js"),
		entryNamed(5432, 2, "postgres", "postgres -D /data"),
	)
	m, _ = update(t, m, runes("/"))
	m = typeText(t, m, "post")
	if len(m.visible) != 1 || m.visible[0].Port != 5432 {
		t.Errorf("expected only postgres visible, got %+v", m.visible)
	}
}

func TestEscClearsFilterAndStopsTyping(t *testing.T) {
	m, _ := loaded(t, entryNamed(3000, 1, "node", "node"), entryNamed(5432, 2, "postgres", "postgres"))
	m, _ = update(t, m, runes("/"))
	m = typeText(t, m, "post")

	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.filtering || m.filterInput.Value() != "" || len(m.visible) != 2 {
		t.Errorf("esc should clear filter and stop typing: filtering=%v value=%q visible=%d",
			m.filtering, m.filterInput.Value(), len(m.visible))
	}
}

func TestEnterConfirmsFilter(t *testing.T) {
	m, _ := loaded(t, entryNamed(3000, 1, "node", "node"), entryNamed(5432, 2, "postgres", "postgres"))
	m, _ = update(t, m, runes("/"))
	m = typeText(t, m, "post")

	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.filtering || len(m.visible) != 1 || m.filterInput.Value() != "post" {
		t.Errorf("enter should keep filter and stop typing: filtering=%v value=%q visible=%d",
			m.filtering, m.filterInput.Value(), len(m.visible))
	}

	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.visible) != 2 {
		t.Errorf("esc in normal mode should clear active filter, got %d rows", len(m.visible))
	}
}

func TestTerminateAsksForConfirmationThenSignals(t *testing.T) {
	m, rec := loaded(t, entryNamed(3000, 1234, "node", "node server.js"))

	m, _ = update(t, m, runes("x"))
	if m.pending == nil {
		t.Fatal("expected pending confirmation after x")
	}
	if !strings.Contains(m.View(), "Terminate PID 1234 (node)? [y/n]") {
		t.Errorf("confirmation prompt missing:\n%s", m.View())
	}
	if rec.calls != 0 {
		t.Fatal("process must not be signalled before confirmation")
	}

	m, cmd := update(t, m, runes("y"))
	if m.pending != nil || cmd == nil {
		t.Fatal("expected confirmation cleared and kill command returned")
	}
	msg, ok := cmd().(killMsg)
	if !ok {
		t.Fatal("kill command did not produce killMsg")
	}
	if rec.calls != 1 || rec.pid != 1234 || rec.force {
		t.Errorf("unexpected kill call: %+v", rec)
	}

	m, next := update(t, m, msg)
	if !strings.Contains(m.notice, "SIGTERM") || m.noticeIsError {
		t.Errorf("unexpected notice: %q", m.notice)
	}
	if next == nil {
		t.Fatal("expected immediate list refresh after kill")
	}
	scan, ok := next().(scanMsg)
	if !ok || scan.periodic {
		t.Errorf("refresh after kill should be a one-off scan, got %+v", scan)
	}
}

func TestForceKillUsesSIGKILL(t *testing.T) {
	m, rec := loaded(t, entryNamed(3000, 1234, "node", "node server.js"))

	m, _ = update(t, m, runes("X"))
	if m.pending == nil || !m.pending.force {
		t.Fatal("expected pending forced kill after X")
	}
	if !strings.Contains(m.View(), "SIGKILL") {
		t.Error("confirmation prompt should mention SIGKILL")
	}

	_, cmd := update(t, m, runes("y"))
	cmd()
	if rec.calls != 1 || !rec.force {
		t.Errorf("expected forced kill call, got %+v", rec)
	}
}

func TestDeclineConfirmationDoesNothing(t *testing.T) {
	for _, key := range []tea.KeyMsg{runes("n"), {Type: tea.KeyEsc}} {
		m, rec := loaded(t, entryNamed(3000, 1234, "node", "node"))
		m, _ = update(t, m, runes("x"))
		m, cmd := update(t, m, key)
		if m.pending != nil || cmd != nil || rec.calls != 0 {
			t.Errorf("key %q should cancel without killing", key.String())
		}
	}
}

func TestKillErrorIsShown(t *testing.T) {
	m, rec := loaded(t, entryNamed(3000, 1234, "node", "node"))
	rec.err = errors.New("permission denied")

	m, _ = update(t, m, runes("x"))
	_, cmd := update(t, m, runes("y"))
	msg := cmd()

	m, _ = update(t, m, msg)
	if !m.noticeIsError || !strings.Contains(m.notice, "permission denied") {
		t.Errorf("expected error notice, got %q", m.notice)
	}
}

func TestUnknownPIDCannotBeTerminated(t *testing.T) {
	m, _ := loaded(t, entryNamed(80, 0, scanner.NotAvailable, scanner.NotAvailable))
	m, _ = update(t, m, runes("x"))
	if m.pending != nil || m.notice == "" || !m.noticeIsError {
		t.Errorf("expected error notice and no confirmation, got pending=%v notice=%q", m.pending, m.notice)
	}
}

func TestTerminateWithoutRowsDoesNothing(t *testing.T) {
	m, _ := loaded(t)
	m, _ = update(t, m, runes("x"))
	if m.pending != nil {
		t.Error("nothing selected, no confirmation expected")
	}
}

func TestWindowResizeSetsTableHeight(t *testing.T) {
	m, _ := loaded(t, entry(80, 1))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 120, Height: 40})
	if m.table.Height() < minTableHeight {
		t.Errorf("table height too small: %d", m.table.Height())
	}
}

func TestQuitKeys(t *testing.T) {
	keys := []tea.KeyMsg{runes("q"), {Type: tea.KeyCtrlC}}
	for _, key := range keys {
		m := New(nil, nil)
		_, cmd := update(t, m, key)
		if cmd == nil {
			t.Fatalf("key %q returned no command", key.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("key %q did not produce tea.QuitMsg", key.String())
		}
	}
}

func TestCtrlCQuitsDuringConfirmation(t *testing.T) {
	m, _ := loaded(t, entry(80, 1))
	m, _ = update(t, m, runes("x"))
	_, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Fatal("ctrl+c returned no command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("ctrl+c did not quit during confirmation")
	}
}
