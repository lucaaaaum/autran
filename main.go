package main

import (
	"autran/internal/autran"
	"autran/internal/epub"
	"autran/internal/progress"
	"autran/internal/tui"
	"autran/internal/utils"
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
	Short: "Convert PDF scans into epub using OCR technology.",
	Long:  `Autran is a command-line tool that utilizes Optical Character Recognition (OCR) and some cool tricks to convert scanned PDF documents into editable epub format.`,
	RunE:  rootCmdExecute,
}

const (
	InputFlag      = "input"
	InputFlagShort = "i"

	LanguageFlag        = "language"
	LanguageFlagShort   = "l"
	LanguageFlagDefault = "por"

	AuthorNameFlag      = "author"
	AuthorNameFlagShort = "a"

	OCRPagesDir = "OCRPages"
)

func rootCmdExecute(cmd *cobra.Command, args []string) error {
	inputFile, err := cmd.Flags().GetString(InputFlag)
	if err != nil {
		return err
	}

	lang, err := cmd.Flags().GetString(LanguageFlag)
	if err != nil {
		return err
	}

	author, err := cmd.Flags().GetString(AuthorNameFlag)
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

	fileName := utils.GetFilenameWithoutExtension(inputFile)

	tmpDir := filepath.Join(os.TempDir(), "autran", fileName)
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("failed to create temporary directory: %v", err)
	}

	autranClient := autran.AutranClient{}
	predictedAmountOfSteps, err := autranClient.PredictAmountOfSteps(inputFile)
	if err != nil {
		return fmt.Errorf("failed to predict amount of steps: %v", err)
	}

	model := tui.NewModel(predictedAmountOfSteps)

	p := tea.NewProgram(model)
	log.SetOutput(tui.NewLogWriter(p))
	autranClient.SetProgressCallback(func(progressType progress.ProgressType, amount int) {
		p.Send(tui.ProgressMsg{ProgressType: progressType, Amount: amount})
	})
	autranClient.SetAdjustTotalCallback(func(progressType progress.ProgressType, amount int) {
		p.Send(tui.AdjustTotalMsg{ProgressType: progressType, Amount: amount})
	})

	go func() {
		book, err := autranClient.ExtractBook(inputFile, tmpDir, lang, author, "")
		if err != nil {
			err = fmt.Errorf("failed to extract book: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}

		e, err := epub.NewEpub(book)
		if err != nil {
			err = fmt.Errorf("failed to build EPUB: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}

		outputPath := fileName + ".epub"
		if err := e.Write(outputPath); err != nil {
			err = fmt.Errorf("failed to write EPUB: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}
		log.Infof("Wrote EPUB to %s", outputPath)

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
	rootCmd.Flags().StringP(AuthorNameFlag, AuthorNameFlagShort, "", "Author name to use for the EPUB metadata. If not provided, the author will be extracted from the OCR pages.")
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
	}
}
