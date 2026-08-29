package main

import (
	"autran/internal/books"
	"autran/internal/debug"
	"autran/internal/epub"
	"autran/internal/pdf"
	"autran/internal/tesseract"
	"autran/internal/tui"
	"autran/internal/utils"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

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

	bookName := utils.GetFilenameWithoutExtension(inputFile)

	tmpDir := filepath.Join(os.TempDir(), "autran", bookName)
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("failed to create temporary directory: %v", err)
	}
	client := tesseract.NewTesseractClient(inputFile, tmpDir, lang)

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
		parsedPages, err := loadCachedOCRPages(bookName)
		if err != nil {
			log.Errorf("Failed to load cached OCR pages: %v", err)
		}

		if len(parsedPages) > 0 {
			log.Infof("Found %d cached OCR pages for %q, skipping OCR", len(parsedPages), bookName)
			p.Send(tui.ProgressMsg{Amount: predictedAmountOfSteps})
		} else {
			texts, err := client.OCR()
			if err != nil {
				err = fmt.Errorf("failed to extract images from PDF: %v", err)
				p.Send(tui.DoneMsg{Err: err})
				return
			}

			parsedPages = make([]*tesseract.OCRPage, 0, len(texts))
			for _, text := range texts {
				parsedPage, err := tesseract.ParseFromHTML(text)
				if err != nil {
					err = fmt.Errorf("failed to parse OCR data from HTML: %v", err)
					p.Send(tui.DoneMsg{Err: err})
					return
				}
				log.Infof("Parsed OCR page with ID: %s", parsedPage.Id)

				if err := writeOCRPageToJSON(parsedPage); err != nil {
					log.Errorf("Failed to write OCR page to JSON: %v", err)
				}

				if err := writeOCRPageOverlay(parsedPage); err != nil {
					log.Errorf("Failed to write OCR page overlay: %v", err)
				}

				parsedPages = append(parsedPages, parsedPage)
			}

			tesseract.ClassifyWords(parsedPages)
		}
		authorName, err := cmd.Flags().GetString(AuthorNameFlag)
		if err != nil {
			err = fmt.Errorf("failed to get author name from flags: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}

		if authorName == "" {
			authorName, err = epub.ExtractAuthorFromOCRPages(parsedPages)
			if err != nil {
				err = fmt.Errorf("failed to extract author from OCR pages: %v", err)
				p.Send(tui.DoneMsg{Err: err})
				return
			}
			log.Infof("Extracted author: %s", authorName)
		}

		book, err := books.FromOCRPages(parsedPages, bookName, authorName, nil)
		if err != nil {
			err = fmt.Errorf("failed to build book from OCR pages: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}

		if err := writeBookToJSON(book, bookName); err != nil {
			log.Errorf("Failed to write book to JSON: %v", err)
		} else {
			log.Infof("Wrote book struct to %s", bookJSONPath(bookName))
		}

		e, err := epub.NewEpub(book)
		if err != nil {
			err = fmt.Errorf("failed to build EPUB: %v", err)
			p.Send(tui.DoneMsg{Err: err})
			return
		}

		outputPath := bookName + ".epub"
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

func writeOCRPageToJSON(page *tesseract.OCRPage) error {
	if err := os.MkdirAll(OCRPagesDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(page, "", "  ")
	if err != nil {
		return err
	}

	name := utils.GetFilenameWithoutExtension(page.ImagePath)
	path := filepath.Join(OCRPagesDir, fmt.Sprintf("%s.json", name))
	return os.WriteFile(path, data, 0644)
}

func writeOCRPageOverlay(page *tesseract.OCRPage) error {
	if err := os.MkdirAll(OCRPagesDir, 0755); err != nil {
		return err
	}

	name := utils.GetFilenameWithoutExtension(page.ImagePath)
	path := filepath.Join(OCRPagesDir, fmt.Sprintf("%s_overlay.png", name))
	return debug.RenderOverlay(page, path)
}

func bookJSONPath(bookName string) string {
	return fmt.Sprintf("%s.book.json", bookName)
}

func writeBookToJSON(book *books.Book, bookName string) error {
	data, err := json.MarshalIndent(book, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(bookJSONPath(bookName), data, 0644)
}

// loadCachedOCRPages returns previously parsed OCR pages for bookName found
// under OCRPagesDir, sorted by page order. It returns a nil slice (not an
// error) when no cache exists yet.
func loadCachedOCRPages(bookName string) ([]*tesseract.OCRPage, error) {
	pattern := filepath.Join(OCRPagesDir, fmt.Sprintf("%s-*.json", bookName))
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("failed to glob cached OCR pages: %v", err)
	}
	sort.Strings(matches)

	pages := make([]*tesseract.OCRPage, 0, len(matches))
	for _, match := range matches {
		data, err := os.ReadFile(match)
		if err != nil {
			return nil, fmt.Errorf("failed to read cached OCR page %s: %v", match, err)
		}

		var page tesseract.OCRPage
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("failed to parse cached OCR page %s: %v", match, err)
		}
		pages = append(pages, &page)
	}

	return pages, nil
}

func main() {
	rootCmd.Flags().StringP(InputFlag, InputFlagShort, "", "Path to the input PDF file")
	rootCmd.Flags().StringP(LanguageFlag, LanguageFlagShort, LanguageFlagDefault, "Tesseract language code to use for OCR (e.g. eng, por)")
	rootCmd.Flags().StringP(AuthorNameFlag, AuthorNameFlagShort, "", "Author name to use for the EPUB metadata. If not provided, the author will be extracted from the OCR pages.")
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Error executing command: %v", err)
	}
}
