package tui

import (
	"fmt"
	"strings"

	prog "autran/internal/progress"
	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	bar     progress.Model
	done    bool
	total   int
	current int
}

func NewModel(progessMap map[prog.ProgressType](int)) Model {
	total := 0
	for _, amount := range progessMap {
		total += amount
	}
	return Model{
		bar:   progress.New(progress.WithDefaultBlend()),
		total: total,
	}
}

type LogMsg string
type ProgressMsg struct {
	ProgressType prog.ProgressType
	Amount       int
}
type DoneMsg struct{ Err error }

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		}
	case LogMsg:
		return m, tea.Println(string(msg))
	case DoneMsg:
		if msg.Err != nil {
			return m, tea.Println(fmt.Sprintf("Error: %v", msg.Err))
		}
		m.done = true
		return m, tea.Quit
	case ProgressMsg:
		m.current += msg.Amount
		cmd := m.bar.SetPercent(float64(m.current) / float64(m.total))
		return m, cmd
	case progress.FrameMsg:
		var cmd tea.Cmd
		m.bar, cmd = m.bar.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.done {
		return tea.NewView("Processing complete!\n")
	}
	return tea.NewView(fmt.Sprintf("Processing %d of %d...\n%s", m.current, m.total, m.bar.View()))
}

type LogWriter struct {
	Program *tea.Program
}

func NewLogWriter(program *tea.Program) LogWriter {
	return LogWriter{Program: program}
}

func (w LogWriter) Write(p []byte) (n int, err error) {
	w.Program.Send(LogMsg(strings.TrimRight(string(p), "\n")))
	return len(p), nil
}
