package tui

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	prog "autran/internal/progress"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type Model struct {
	order    []prog.ProgressType
	bars     map[prog.ProgressType]progress.Model
	amounts  map[prog.ProgressType]int
	current  map[prog.ProgressType]int
	totalBar progress.Model
	done     bool
	total    int
	totalCur int
}

var progressLabels = map[prog.ProgressType]string{
	prog.ProgressExtractingImages:    "Extracting images",
	prog.ProgressFixingRotation:      "Fixing rotation",
	prog.ProgressOCRing:              "OCRing",
	prog.ProgressClassifyingWords:    "Classifying words",
	prog.ProgressExtractingChapters:  "Extracting chapters",
	prog.ProgressExtractingBookTitle: "Extracting book title",
	prog.ProgressExtractingAuthor:    "Extracting author",
	prog.ProgressExtractingMetadata:  "Extracting metadata",
	prog.ProgressGeneratingEPUB:      "Generating EPUB",
}

const huesPerBar = 6

func rainbowBarColors(n int) [][]color.Color {
	bars := make([][]color.Color, n)
	for i := range n {
		startHue := 300 * float64(i) / float64(n)
		endHue := 300 * float64(i+1) / float64(n)

		stops := make([]color.Color, huesPerBar)
		for j := range huesPerBar {
			hue := startHue + (endHue-startHue)*float64(j)/float64(huesPerBar-1)
			stops[j] = lipgloss.Color(hslToHex(hue, 1, 0.5))
		}
		bars[i] = stops
	}
	return bars
}

func hslToHex(h, s, l float64) string {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2

	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}

	return fmt.Sprintf("#%02x%02x%02x",
		int(math.Round((r+m)*255)),
		int(math.Round((g+m)*255)),
		int(math.Round((b+m)*255)),
	)
}

func NewModel(progessMap map[prog.ProgressType](int)) Model {
	order := make([]prog.ProgressType, 0, len(progessMap))
	for progressType := range progessMap {
		order = append(order, progressType)
	}
	slices.Sort(order)

	barColors := rainbowBarColors(len(order))

	bars := make(map[prog.ProgressType](progress.Model), len(order))
	current := make(map[prog.ProgressType](int), len(order))
	total := 0
	for i, progressType := range order {
		bars[progressType] = progress.New(progress.WithColors(barColors[i]...))
		current[progressType] = 0
		total += progessMap[progressType]
	}

	return Model{
		order:    order,
		bars:     bars,
		amounts:  progessMap,
		current:  current,
		totalBar: progress.New(progress.WithDefaultBlend()),
		total:    total,
	}
}

type LogMsg string
type ProgressMsg struct {
	ProgressType prog.ProgressType
	Amount       int
}
type AdjustTotalMsg struct {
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
	case AdjustTotalMsg:
		if _, ok := m.bars[msg.ProgressType]; !ok {
			return m, nil
		}
		m.amounts[msg.ProgressType] += msg.Amount
		m.total += msg.Amount

		var cmds []tea.Cmd
		bar := m.bars[msg.ProgressType]
		percent := 0.0
		if amount := m.amounts[msg.ProgressType]; amount > 0 {
			percent = float64(m.current[msg.ProgressType]) / float64(amount)
		}
		cmds = append(cmds, bar.SetPercent(percent))
		m.bars[msg.ProgressType] = bar
		if m.total > 0 {
			cmds = append(cmds, m.totalBar.SetPercent(float64(m.totalCur)/float64(m.total)))
		}
		return m, tea.Batch(cmds...)
	case ProgressMsg:
		m.totalCur += msg.Amount

		var cmds []tea.Cmd
		if bar, ok := m.bars[msg.ProgressType]; ok {
			m.current[msg.ProgressType] += msg.Amount
			percent := 0.0
			if amount := m.amounts[msg.ProgressType]; amount > 0 {
				percent = float64(m.current[msg.ProgressType]) / float64(amount)
			}
			cmds = append(cmds, bar.SetPercent(percent))
			m.bars[msg.ProgressType] = bar
		}
		if m.total > 0 {
			cmds = append(cmds, m.totalBar.SetPercent(float64(m.totalCur)/float64(m.total)))
		}
		return m, tea.Batch(cmds...)
	case progress.FrameMsg:
		var cmds []tea.Cmd
		var cmd tea.Cmd

		m.totalBar, cmd = m.totalBar.Update(msg)
		cmds = append(cmds, cmd)

		for progressType, bar := range m.bars {
			bar, cmd = bar.Update(msg)
			m.bars[progressType] = bar
			cmds = append(cmds, cmd)
		}
		return m, tea.Batch(cmds...)
	}
	return m, nil
}

func (m Model) View() tea.View {
	if m.done {
		return tea.NewView("Processing complete!\n")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Processing %d of %d...\n", m.totalCur, m.total)
	b.WriteString(m.totalBar.View())
	b.WriteString("\n")

	for _, progressType := range m.order {
		fmt.Fprintf(&b, "%-22s %s\n", progressLabels[progressType], m.bars[progressType].View())
	}

	return tea.NewView(b.String())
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
