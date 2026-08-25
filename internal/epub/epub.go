package epub

import (
	"autran/internal/books"
	"bytes"
	"fmt"
	"html/template"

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

func NewEpub(book *books.Book) (*goEpub.Epub, error) {
	e, err := goEpub.NewEpub(book.Title)
	if err != nil {
		return nil, fmt.Errorf("failed to create new EPUB: %w", err)
	}

	e.SetAuthor(book.Author)

	for i, chapter := range book.Chapters {
		body, err := renderChapter(chapter)
		if err != nil {
			return nil, fmt.Errorf("failed to render chapter %d: %w", i+1, err)
		}

		if _, err := e.AddSection(body, chapter.Title, "", ""); err != nil {
			return nil, fmt.Errorf("failed to add section to EPUB: %w", err)
		}
	}

	return e, nil
}

func renderChapter(chapter books.Chapter) (string, error) {
	data := pageData{
		Title:      chapter.Title,
		Paragraphs: paragraphsFromChapter(chapter),
	}

	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute page template: %w", err)
	}

	return buf.String(), nil
}

func paragraphsFromChapter(chapter books.Chapter) []string {
	paragraphs := make([]string, 0, len(chapter.Paragraphs))
	for _, paragraph := range chapter.Paragraphs {
		if paragraph.Text == "" {
			continue
		}
		paragraphs = append(paragraphs, paragraph.Text)
	}
	return paragraphs
}
