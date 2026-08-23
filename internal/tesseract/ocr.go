package tesseract

import (
	"github.com/PuerkitoBio/goquery"
)

type OCRPage struct {
	Id         string
	ImagePath  string
	Resolution vector2D
	BBox       bbox
	Areas      []OCRArea
}

type OCRArea struct {
	Id         string
	BBox       bbox
	Paragraphs []OCRPar
}

type OCRPar struct {
	Id       string
	Language string
	BBox     bbox
	Lines    []OCRLine
}

type OCRLine struct {
	Id    string
	BBox  bbox
	Words []OCRWord
}

type OCRWord struct {
	Id   string
	Word string
}

type bbox struct {
	Initial vector2D
	Final   vector2D
}

type vector2D struct {
	X int
	Y int
}

func ParseFromHTML(html string) (*OCRPage, error) {

}
