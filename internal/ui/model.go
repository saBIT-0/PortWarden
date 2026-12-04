package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/saBIT-0/PortWarden/internal/scanner"
)

const (
	refreshInterval = 2 * time.Second
	scanTimeout     = 5 * time.Second
	killTimeout     = 5 * time.Second
	defaultWidth    = 100
	minTableHeight  = 3
	titleHeight     = 1
	tableBorder     = 2
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("230")).
			Background(lipgloss.Color("62")).
			Padding(0, 1)

	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	keyStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("111"))
	labelStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("111"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	noticeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("78"))
	confirmStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))

	baseStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))

	detailStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)
)

type ScanFunc func(ctx context.Context) ([]scanner.Entry, error)

type KillFunc func(ctx context.Context, pid int, force bool) error

type scanMsg struct {
	entries  []scanner.Entry
	err      error
	periodic bool
}

type tickMsg time.Time

type killMsg struct {
	entry scanner.Entry
	force bool
	err   error
}

type killRequest struct {
	entry scanner.Entry
	force bool
}

type Model struct {
	table         table.Model
	filterInput   textinput.Model
	entries       []scanner.Entry
	visible       []scanner.Entry
	scan          ScanFunc
	kill          KillFunc
	filtering     bool
	pending       *killRequest
	notice        string
	noticeIsError bool
	err           error
	width         int
	height        int
}

func New(scan ScanFunc, kill KillFunc) Model {
	columns := []table.Column{
		{Title: "Port", Width: 6},
		{Title: "Proto", Width: 6},
		{Title: "PID", Width: 7},
		{Title: "Name", Width: 18},
		{Title: "Mem (MB)", Width: 9},
		{Title: "Command", Width: 36},
		{Title: "Cwd", Width: 28},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(styles)

	input := textinput.New()
	input.Prompt = "/ "
	input.Placeholder = "port, name or command"
	input.CharLimit = 64

	return Model{
		table:       t,
		filterInput: input,
		scan:        scan,
		kill:        kill,
		width:       defaultWidth,
	}
}

func (m Model) Init() tea.Cmd {
	return m.scanCmd(true)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd := m.handle(msg)
	next.resizeTable()
	return next, cmd
}

func (m Model) handle(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case scanMsg:
		m.applyScan(msg)
		if msg.periodic {
			return m, tickCmd()
		}
		return m, nil
	case tickMsg:
		return m, m.scanCmd(true)
	case killMsg:
		m.applyKill(msg)
		return m, m.scanCmd(false)
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.filtering {
		var cmd tea.Cmd
		m.filterInput, cmd = m.filterInput.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	switch {
	case m.pending != nil:
		return m.handleConfirmKey(msg)
	case m.filtering:
		return m.handleFilterKey(msg)
	}
	return m.handleNormalKey(msg)
}

func (m Model) handleConfirmKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		req := *m.pending
		m.pending = nil
		return m, m.killCmd(req)
	case "n", "N", "esc":
		m.pending = nil
	}
	return m, nil
}

func (m Model) handleFilterKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.filterInput.SetValue("")
		m.filterInput.Blur()
		m.filtering = false
		m.rebuild()
		return m, nil
	case "enter":
		m.filterInput.Blur()
		m.filtering = false
		return m, nil
	case "up", "down":
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.filterInput, cmd = m.filterInput.Update(msg)
	m.rebuild()
	return m, cmd
}

func (m Model) handleNormalKey(msg tea.KeyMsg) (Model, tea.Cmd) {
	m.notice = ""
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "/":
		m.filtering = true
		return m, m.filterInput.Focus()
	case "esc":
		if m.filterInput.Value() != "" {
			m.filterInput.SetValue("")
			m.rebuild()
		}
		return m, nil
	case "x":
		return m.requestKill(false), nil
	case "X":
		return m.requestKill(true), nil
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m Model) requestKill(force bool) Model {
	entry, ok := m.selected()
	if !ok {
		return m
	}
	if entry.PID <= 0 {
		m.notice = fmt.Sprintf("PID of port %d is unknown (insufficient permissions?)", entry.Port)
		m.noticeIsError = true
		return m
	}
	m.pending = &killRequest{entry: entry, force: force}
	return m
}

func (m Model) scanCmd(periodic bool) tea.Cmd {
	scan := m.scan
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), scanTimeout)
		defer cancel()
		entries, err := scan(ctx)
		return scanMsg{entries: entries, err: err, periodic: periodic}
	}
}

func (m Model) killCmd(req killRequest) tea.Cmd {
	kill := m.kill
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), killTimeout)
		defer cancel()
		err := kill(ctx, req.entry.PID, req.force)
		return killMsg{entry: req.entry, force: req.force, err: err}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshInterval, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *Model) applyScan(msg scanMsg) {
	if msg.err != nil {
		m.err = msg.err
		return
	}
	m.err = nil
	m.entries = msg.entries
	m.rebuild()
}

func (m *Model) applyKill(msg killMsg) {
	signal := "SIGTERM"
	if msg.force {
		signal = "SIGKILL"
	}
	target := fmt.Sprintf("PID %d (%s)", msg.entry.PID, msg.entry.Name)
	if msg.err != nil {
		m.notice = fmt.Sprintf("Failed to send %s to %s: %v", signal, target, msg.err)
		m.noticeIsError = true
		return
	}
	m.notice = fmt.Sprintf("Sent %s to %s", signal, target)
	m.noticeIsError = false
}

func (m *Model) rebuild() {
	selected := ""
	if e, ok := m.selected(); ok {
		selected = entryKey(e)
	}
	cursor := m.table.Cursor()

	m.visible = filterEntries(m.entries, m.filterInput.Value())
	m.table.SetRows(buildRows(m.visible))
	if len(m.visible) == 0 {
		return
	}

	target := min(cursor, len(m.visible)-1)
	for i, e := range m.visible {
		if selected != "" && entryKey(e) == selected {
			target = i
			break
		}
	}
	m.table.SetCursor(target)
}

func (m Model) selected() (scanner.Entry, bool) {
	cursor := m.table.Cursor()
	if cursor < 0 || cursor >= len(m.visible) {
		return scanner.Entry{}, false
	}
	return m.visible[cursor], true
}

func (m *Model) resizeTable() {
	if m.height <= 0 {
		return
	}
	used := titleHeight + tableBorder +
		lipgloss.Height(m.detailView()) +
		lipgloss.Height(m.statusView()) +
		lipgloss.Height(m.helpView())
	m.table.SetHeight(max(m.height-used, minTableHeight))
}

func (m Model) View() string {
	counter := helpStyle.Render(fmt.Sprintf("%d/%d ports", len(m.visible), len(m.entries)))
	title := titleStyle.Render("portwarden") + " " + counter

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		baseStyle.Render(m.table.View()),
		m.detailView(),
		m.statusView(),
		m.helpView(),
	)
}

func (m Model) detailView() string {
	style := detailStyle.Width(max(m.width-2, 20))
	entry, ok := m.selected()
	if !ok {
		return style.Render(helpStyle.Render("No process selected"))
	}
	body := labelStyle.Render("Command") + "  " + entry.Command + "\n" +
		labelStyle.Render("Cwd    ") + "  " + entry.Cwd
	return style.Render(body)
}

func (m Model) statusView() string {
	var line string
	switch {
	case m.pending != nil:
		line = confirmStyle.Render(confirmPrompt(*m.pending))
	case m.filtering:
		line = m.filterInput.View()
	case m.notice != "" && m.noticeIsError:
		line = errorStyle.Render(m.notice)
	case m.notice != "":
		line = noticeStyle.Render(m.notice)
	case m.err != nil:
		line = errorStyle.Render("scan error: " + m.err.Error())
	case m.filterInput.Value() != "":
		line = helpStyle.Render("filter: " + m.filterInput.Value())
	default:
		line = " "
	}
	return lipgloss.NewStyle().Width(m.width).Render(line)
}

func (m Model) helpView() string {
	var items []string
	switch {
	case m.pending != nil:
		items = []string{helpItem("y", "confirm"), helpItem("n/esc", "cancel")}
	case m.filtering:
		items = []string{
			helpItem("type", "filter live"),
			helpItem("enter", "accept"),
			helpItem("esc", "clear"),
			helpItem("↑/↓", "move"),
		}
	default:
		items = []string{
			helpItem("↑/↓ j/k", "move"),
			helpItem("/", "filter"),
			helpItem("x", "terminate (SIGTERM)"),
			helpItem("X", "kill (SIGKILL)"),
			helpItem("q", "quit"),
		}
		if m.filterInput.Value() != "" {
			items = append(items, helpItem("esc", "clear filter"))
		}
	}
	line := strings.Join(items, helpStyle.Render(" • "))
	return lipgloss.NewStyle().Width(m.width).Render(line)
}

func helpItem(key, desc string) string {
	return keyStyle.Render(key) + " " + helpStyle.Render(desc)
}

func confirmPrompt(req killRequest) string {
	if req.force {
		return fmt.Sprintf("Kill PID %d (%s) with SIGKILL? [y/n]", req.entry.PID, req.entry.Name)
	}
	return fmt.Sprintf("Terminate PID %d (%s)? [y/n]", req.entry.PID, req.entry.Name)
}

func filterEntries(entries []scanner.Entry, query string) []scanner.Entry {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return entries
	}
	result := make([]scanner.Entry, 0, len(entries))
	for _, e := range entries {
		if matches(e, query) {
			result = append(result, e)
		}
	}
	return result
}

func matches(e scanner.Entry, query string) bool {
	return strings.Contains(strconv.Itoa(e.Port), query) ||
		strings.Contains(strings.ToLower(e.Name), query) ||
		strings.Contains(strings.ToLower(e.Command), query)
}

func formatMemory(e scanner.Entry) string {
	if !e.MemoryKnown {
		return scanner.NotAvailable
	}
	return fmt.Sprintf("%.1f", e.MemoryMB)
}

func entryKey(e scanner.Entry) string {
	return fmt.Sprintf("%d/%s/%d", e.Port, e.Protocol, e.PID)
}

func buildRows(entries []scanner.Entry) []table.Row {
	rows := make([]table.Row, 0, len(entries))
	for _, e := range entries {
		pid := scanner.NotAvailable
		if e.PID > 0 {
			pid = strconv.Itoa(e.PID)
		}
		rows = append(rows, table.Row{
			strconv.Itoa(e.Port),
			e.Protocol,
			pid,
			e.Name,
			formatMemory(e),
			e.Command,
			e.Cwd,
		})
	}
	return rows
}
