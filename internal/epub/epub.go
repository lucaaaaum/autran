package epub

import (
	"autran/internal/tesseract"
	"bytes"
	"fmt"
	"html/template"
	"strings"

	goEpub "github.com/go-shiori/go-epub"
)

var pageTmpl = template.
	Must(template.New("page").
		Parse(`
			<h1>{{.Title}}</h1>
			{{range .Paragraphs}}
				<p>{{.}}</p>
			{{end}}`))

type pageData struct {
	Title      string
	Paragraphs []string
}

func NewEpub(title, author string, pages []*tesseract.OCRPage) (*goEpub.Epub, error) {
	e, err := goEpub.NewEpub(title)
	if err != nil {
		return nil, fmt.Errorf("failed to create new EPUB: %w", err)
	}

	e.SetAuthor(author)

	for i, page := range pages {
		sectionTitle := fmt.Sprintf("Page %d", i+1)

		body, err := renderPage(page, sectionTitle)
		if err != nil {
			return nil, fmt.Errorf("failed to render page %d: %w", i+1, err)
		}

		if _, err := e.AddSection(body, sectionTitle, "", ""); err != nil {
			return nil, fmt.Errorf("failed to add section to EPUB: %w", err)
		}
	}

	return e, nil
}

func renderPage(page *tesseract.OCRPage, title string) (string, error) {
	data := pageData{
		Title:      title,
		Paragraphs: paragraphsFromPage(page),
	}

	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute page template: %w", err)
	}

	return buf.String(), nil
}

func paragraphsFromPage(page *tesseract.OCRPage) []string {
	paragraphs := make([]string, 0)
	for _, area := range page.Areas {
		for _, paragraph := range area.Paragraphs {
			text := paragraphText(paragraph)
			if text == "" {
				continue
			}
			paragraphs = append(paragraphs, text)
		}
	}
	return paragraphs
}

func paragraphText(paragraph *tesseract.OCRParagraph) string {
	words := make([]string, 0)
	for _, line := range paragraph.Lines {
		for _, word := range line.Words {
			words = append(words, word.Word)
		}
	}
	return strings.Join(words, " ")
}
