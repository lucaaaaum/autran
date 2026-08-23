package main

import (
	"autran/internal/pdf"
	"autran/internal/tesseract"
	"autran/internal/tui"
	"errors"
	"fmt"
	"os"
	"path/filepath"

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

	tmpDir, err := os.MkdirTemp("", "autran")
	if err != nil {
		return fmt.Errorf("failed to create temporary directory: %v", err)
	}
	defer os.RemoveAll(tmpDir)
	client := tesseract.NewTesseractClient(inputFile, tmpDir, language)

	predictedAmountOfSteps, err := client.PredictedAmountOfSteps()
	if err != nil {
		return fmt.Errorf("failed to predict amount of steps: %v", err)
	}

	model := tui.NewModel(predictedAmountOfSteps)

	p := tea.NewProgram(model)
	log.SetOutput(tui.NewLogWriter(p))
	client.SetProgressCallback(func(progressType tesseract.ProgressType, amount int) {
		p.Send(tui.ProgressMsg{Amount: amount})
	})

	go func() {
		texts, err := client.OCR()
		if err != nil {
			err = fmt.Errorf("failed to extract images from PDF: %v", err)
			p.Send(tui.DoneMsg{Err: err})
		}

		for _, text := range texts {
			parsedPage, err := tesseract.ParseFromHTML(text)
			if err != nil {
				err = fmt.Errorf("failed to parse OCR data from HTML: %v", err)
				p.Send(tui.DoneMsg{Err: err})
			}
			log.Infof("Parsed OCR page with ID: %s", parsedPage.Id)
		}

		p.Send(tui.DoneMsg{Err: nil})
	}()

	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}

	return nil
}

func main() {
	rootCmd.Flags().StringP(InputFlag, InputFlagShort, "", "Path to the input PDF file")
	rootCmd.Flags().StringP(LanguageFlag, LanguageFlagShort, LanguageFlagDefault, "Tesseract language code to use for OCR (e.g. eng, por)")
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
	}
}
