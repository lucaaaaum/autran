package main

import (
	"autran/internal/pdf"
	"autran/internal/tesseract"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "autran",
	Short: "Convert PDF scans into text using OCR technology.",
	Long:  `Autran is a command-line tool that utilizes Optical Character Recognition (OCR) to convert scanned PDF documents into editable text format.`,
	RunE:  rootCmdExecute,
}

const (
	InputFlag      = "input"
	InputFlagShort = "i"

	LanguageFlag        = "language"
	LanguageFlagShort   = "l"
	LanguageFlagDefault = "por"
)

func rootCmdExecute(cmd *cobra.Command, args []string) error {
	inputFile, err := cmd.Flags().GetString(InputFlag)
	if err != nil {
		return err
	}

	language, err := cmd.Flags().GetString(LanguageFlag)
	if err != nil {
		return err
	}

	if inputFile == "" {
		return cmd.Usage()
	}

	if _, err := os.Stat(inputFile); os.IsNotExist(err) {
		return fmt.Errorf("input file does not exist: %s", inputFile)
	}

	ext := filepath.Ext(inputFile)
	if ext != ".pdf" {
		return errors.New("input file must be a PDF")
	}

	numberOfPages, err := pdf.GetNumberOfPagesFromPDFFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to get number of pages from PDF: %v", err)
	}
	log.Infof("Number of pages in PDF: %d", numberOfPages)

	model := model{
		bar:     progress.New(progress.WithDefaultBlend()),
		done:    false,
		total:   numberOfPages * 2,
		current: 0,
	}

	p := tea.NewProgram(model)
	log.SetOutput(teaLogWriter{program: p})

	go func() {
		tmpDir, err := os.MkdirTemp("", "autran")
		if err != nil {
			err = fmt.Errorf("failed to create temporary directory: %v", err)
			p.Send(doneMsg{err: err})
		}
		defer os.RemoveAll(tmpDir)

		client := tesseract.NewTesseractClient(inputFile, tmpDir, language)
		client.SetProgressCallback(func(progressType tesseract.ProgressType) {
			p.Send(progressMsg{amount: 1})
		})
		images, err := client.ExtractImages()
		if err != nil {
			err = fmt.Errorf("failed to extract images from PDF: %v", err)
			p.Send(doneMsg{err: err})
		}

		for _, image := range images {
			content, err := client.OCRImage(image)
			if err != nil {
				err = fmt.Errorf("failed to perform OCR on image %s: %v", image.GetPath(), err)
				p.Send(doneMsg{err: err})
			}
			log.Infof("Extracted text from %s:\n%s\n", image.GetPath(), content)
		}

		p.Send(doneMsg{err: nil})
	}()

	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}

	return nil
}

type model struct {
	bar     progress.Model
	done    bool
	total   int
	current int
}

func (m model) Init() tea.Cmd {
	return nil
}

type logMsg string
type progressMsg struct{ amount int }
type doneMsg struct{ err error }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		}
	case logMsg:
		return m, tea.Println(string(msg))
	case doneMsg:
		if msg.err != nil {
			return m, tea.Println(fmt.Sprintf("Error: %v", msg.err))
		}
		m.done = true
		return m, tea.Quit
	case progressMsg:
		m.current += msg.amount
		cmd := m.bar.SetPercent(float64(m.current) / float64(m.total))
		return m, cmd
	case progress.FrameMsg:
		var cmd tea.Cmd
		m.bar, cmd = m.bar.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) View() tea.View {
	if m.done {
		return tea.NewView("Processing complete!\n")
	}
	return tea.NewView(fmt.Sprintf("Processing %d of %d...\n%s", m.current, m.total, m.bar.View()))
}

type teaLogWriter struct {
	program *tea.Program
}

func (w teaLogWriter) Write(p []byte) (n int, err error) {
	w.program.Send(logMsg(strings.TrimRight(string(p), "\n")))
	return len(p), nil
}

func main() {
	rootCmd.Flags().StringP(InputFlag, InputFlagShort, "", "Path to the input PDF file")
	rootCmd.Flags().StringP(LanguageFlag, LanguageFlagShort, LanguageFlagDefault, "Tesseract language code to use for OCR (e.g. eng, por)")
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
	}
}
