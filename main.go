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

	model := tui.NewModel(numberOfPages * 2)

	p := tea.NewProgram(model)
	log.SetOutput(tui.NewLogWriter(p))

	go func() {
		tmpDir, err := os.MkdirTemp("", "autran")
		if err != nil {
			err = fmt.Errorf("failed to create temporary directory: %v", err)
			p.Send(tui.DoneMsg{Err: err})
		}
		defer os.RemoveAll(tmpDir)

		client := tesseract.NewTesseractClient(inputFile, tmpDir, language)
		client.SetProgressCallback(func(progressType tesseract.ProgressType) {
			p.Send(tui.ProgressMsg{Amount: 1})
		})
		images, err := client.ExtractImages()
		if err != nil {
			err = fmt.Errorf("failed to extract images from PDF: %v", err)
			p.Send(tui.DoneMsg{Err: err})
		}

		for _, image := range images {
			content, err := client.OCRImage(image)
			if err != nil {
				err = fmt.Errorf("failed to perform OCR on image %s: %v", image.GetPath(), err)
				p.Send(tui.DoneMsg{Err: err})
			}
			log.Infof("Extracted text from %s:\n%s\n", image.GetPath(), content)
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
