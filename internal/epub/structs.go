package epub

import (
	"autran/internal/tesseract"
	"time"
)

type Book struct {
	Title    string
	Author   string
	Metadata BookMetadata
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

func (b *Book) FromOCRPages(pages []*tesseract.OCRPage, title, author string) {

}
