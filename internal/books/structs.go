package books

import (
	"autran/internal/tesseract"
	"fmt"
	"strings"
	"time"
)

type Book struct {
	Title    string
	Author   string
	Metadata BookMetadata
	Chapters []Chapter
}

type BookMetadata struct {
	PublishedAt time.Time
	Publisher   string
	Language    string
	ISBN        string
}

type Chapter struct {
	Title      string
	Paragraphs []Paragraph
}

type Paragraph struct {
	Text string
}

func FromOCRPages(pages []*tesseract.OCRPage, title, author string, chaptersNames []string) (*Book, error) {
	book := &Book{}
	var err error

	book.Title = title
	if book.Title == "" {
		book.Title, err = extractTitle(pages)
		if err != nil {
			return nil, err
		}
	}

	book.Author = author
	if book.Author == "" {
		book.Author, err = extractAuthor(pages)
		if err != nil {
			return nil, err
		}
	}

	if len(chaptersNames) == 0 {
		chaptersNames, err = extractChapterNames(pages)
		if err != nil {
			return nil, err
		}
	}

	chapters, err := extractChapters(pages, chaptersNames)
	if err != nil {
		return nil, err
	}
	book.Chapters = chapters

	return book, nil
}

func extractTitle(_ []*tesseract.OCRPage) (string, error) {
	// todo: to be implemented
	return "", nil
}

func extractAuthor(_ []*tesseract.OCRPage) (string, error) {
	// todo: to be implemented
	return "", nil
}

func extractChapterNames(_ []*tesseract.OCRPage) ([]string, error) {
	// todo: to be implemented
	return []string{}, nil
}

func extractChapters(pages []*tesseract.OCRPage, _ []string) ([]Chapter, error) {
	// todo: to be implemented
	chapters := make([]Chapter, 0)
	for pageNumber, page := range pages {
		pageParagraphs, err := extractParagraphsFromPage(page)
		if err != nil {
			return nil, fmt.Errorf("failed to extract paragraphs from page %d: %v", pageNumber+1, err)
		}
		pageAsChapter := Chapter{
			Title:      fmt.Sprintf("Page %d", pageNumber+1),
			Paragraphs: pageParagraphs,
		}
		chapters = append(chapters, pageAsChapter)
	}
	return chapters, nil
}

func extractParagraphsFromPage(page *tesseract.OCRPage) ([]Paragraph, error) {
	pageParagraphs := make([]Paragraph, 0)
	for _, pageAreas := range page.Areas {
		for _, paragraph := range pageAreas.Paragraphs {
			paragraphText := ""
			for _, line := range paragraph.Lines {
				words := make([]string, 0)
				for _, word := range line.Words {
					if word.Type == tesseract.WordTypeHeader {
						continue
					}
					words = append(words, word.Word)
				}
				lineText := strings.Join(words, " ")
				paragraphText = paragraphText + " " + lineText
			}
			pageParagraphs = append(pageParagraphs, Paragraph{Text: paragraphText})
		}
	}
	return pageParagraphs, nil
}
