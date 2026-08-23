package tesseract

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/PuerkitoBio/goquery"
)

type OCRPage struct {
	Id         string
	ImagePath  string
	Resolution vector2D
	BBox       bbox
	Areas      []*OCRArea
}

type OCRArea struct {
	Id         string
	BBox       bbox
	Paragraphs []*OCRPar
}

type OCRPar struct {
	Id       string
	Language string
	BBox     bbox
	Lines    []*OCRLine
}

type OCRLine struct {
	Id    string
	BBox  bbox
	Words []*OCRWord
}

type OCRWord struct {
	Id   string
	BBox bbox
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
	log.Info("Parsing OCR data from HTML")
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %v", err)
	}

	pageSelection := doc.Find("div.ocr_page").First()

	return parsePage(pageSelection)
}

func parsePage(pageSelection *goquery.Selection) (*OCRPage, error) {
	log.Info("Parsing OCR page")
	titleAttr := pageSelection.AttrOr("title", "")
	if titleAttr == "" {
		return nil, fmt.Errorf("missing title attribute in ocr_page")
	}
	path, bbox, resolution, err := parsePageTitle(titleAttr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse page title: %v", err)
	}

	areas := make([]*OCRArea, 0)
	pageSelection.Find("div.ocr_carea").Each(func(i int, areaSelection *goquery.Selection) {
		area, err := parseArea(areaSelection)
		if err != nil {
			log.Errorf("failed to parse area: %v", err)
			return
		}
		areas = append(areas, area)
	})

	ocrPage := &OCRPage{
		Id:         pageSelection.AttrOr("id", ""),
		ImagePath:  path,
		Resolution: resolution,
		BBox:       bbox,
		Areas:      areas,
	}

	return ocrPage, nil
}

func parsePageTitle(title string) (string, bbox, vector2D, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 3 {
		return "", bbox{}, vector2D{}, fmt.Errorf("invalid title format: %s", title)
	}

	path := ""
	bbox := bbox{}
	resolution := vector2D{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return path, bbox, resolution, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		switch key {
		case "image":
			path = value
		case "bbox":
			b, err := parseBBox(value)
			if err != nil {
				return path, b, resolution, fmt.Errorf("failed to parse bbox: %v", err)
			}
			bbox = b
		case "scan_res":
			res, err := parseVector2D(value)
			if err != nil {
				return path, bbox, res, fmt.Errorf("failed to parse scan_res: %v", err)
			}
			resolution = res
		}
	}

	return path, bbox, resolution, nil
}

func parseBBox(bboxStr string) (bbox, error) {
	coords := strings.Split(bboxStr, " ")
	if len(coords) != 4 {
		return bbox{}, fmt.Errorf("invalid bbox format: %s", bboxStr)
	}

	var b bbox
	var err error
	b.Initial.X, err = strconv.Atoi(coords[0])
	if err != nil {
		return bbox{}, fmt.Errorf("invalid initial X coordinate: %v", err)
	}
	b.Initial.Y, err = strconv.Atoi(coords[1])
	if err != nil {
		return bbox{}, fmt.Errorf("invalid initial Y coordinate: %v", err)
	}
	b.Final.X, err = strconv.Atoi(coords[2])
	if err != nil {
		return bbox{}, fmt.Errorf("invalid final X coordinate: %v", err)
	}
	b.Final.Y, err = strconv.Atoi(coords[3])
	if err != nil {
		return bbox{}, fmt.Errorf("invalid final Y coordinate: %v", err)
	}

	return b, nil
}

func parseVector2D(vectorStr string) (vector2D, error) {
	coords := strings.Split(vectorStr, " ")
	if len(coords) != 2 {
		return vector2D{}, fmt.Errorf("invalid vector format: %s", vectorStr)
	}

	var v vector2D
	var err error
	v.X, err = strconv.Atoi(coords[0])
	if err != nil {
		return vector2D{}, fmt.Errorf("invalid X coordinate: %v", err)
	}
	v.Y, err = strconv.Atoi(coords[1])
	if err != nil {
		return vector2D{}, fmt.Errorf("invalid Y coordinate: %v", err)
	}

	return v, nil
}

func parseArea(areaSelection *goquery.Selection) (*OCRArea, error) {
	log.Info("Parsing OCR area")
	titleAttr := areaSelection.AttrOr("title", "")
	if titleAttr == "" {
		return nil, fmt.Errorf("missing title attribute in ocr_carea")
	}

	bbox, err := parseAreaTitle(titleAttr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse area title: %v", err)
	}

	paragraphs := make([]*OCRPar, 0)
	areaSelection.Find("p.ocr_par").Each(func(i int, parSelection *goquery.Selection) {
		par, err := parseParagraph(parSelection)
		if err != nil {
			log.Errorf("failed to parse paragraph: %v", err)
			return
		}
		paragraphs = append(paragraphs, par)
	})

	area := &OCRArea{
		Id:   areaSelection.AttrOr("id", ""),
		BBox: bbox,
	}

	return area, nil
}

func parseAreaTitle(title string) (bbox, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return bbox{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := bbox{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return bbox, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		if key == "bbox" {
			b, err := parseBBox(value)
			if err != nil {
				return b, fmt.Errorf("failed to parse bbox: %v", err)
			}
			bbox = b
		}
	}

	return bbox, nil
}

func parseParagraph(parSelection *goquery.Selection) (*OCRPar, error) {
	log.Info("Parsing OCR paragraph")
	titleAttr := parSelection.AttrOr("title", "")
	if titleAttr == "" {
		return nil, fmt.Errorf("missing title attribute in ocr_par")
	}

	bbox, err := parseParagraphTitle(titleAttr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse paragraph title: %v", err)
	}

	lines := make([]*OCRLine, 0)
	parSelection.Find("span.ocr_line").Each(func(i int, lineSelection *goquery.Selection) {
		line, err := parseLine(lineSelection)
		if err != nil {
			log.Errorf("failed to parse line: %v", err)
			return
		}
		lines = append(lines, line)
	})

	par := &OCRPar{
		Id:       parSelection.AttrOr("id", ""),
		Language: parSelection.AttrOr("lang", ""),
		BBox:     bbox,
		Lines:    lines,
	}

	return par, nil
}

func parseParagraphTitle(title string) (bbox, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return bbox{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := bbox{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return bbox, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		if key == "bbox" {
			b, err := parseBBox(value)
			if err != nil {
				return b, fmt.Errorf("failed to parse bbox: %v", err)
			}
			bbox = b
		}
	}

	return bbox, nil
}

func parseLine(lineSelection *goquery.Selection) (*OCRLine, error) {
	log.Info("Parsing OCR line")
	titleAttr := lineSelection.AttrOr("title", "")
	if titleAttr == "" {
		return nil, fmt.Errorf("missing title attribute in ocr_line")
	}

	bbox, err := parseLineTitle(titleAttr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse line title: %v", err)
	}

	words := make([]*OCRWord, 0)
	lineSelection.Find("span.ocrx_word").Each(func(i int, wordSelection *goquery.Selection) {
		word, err := parseWord(wordSelection)
		if err != nil {
			log.Errorf("failed to parse word: %v", err)
			return
		}
		words = append(words, word)
	})

	line := &OCRLine{
		Id:    lineSelection.AttrOr("id", ""),
		BBox:  bbox,
		Words: words,
	}

	return line, nil
}

func parseLineTitle(title string) (bbox, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return bbox{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := bbox{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return bbox, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		if key == "bbox" {
			b, err := parseBBox(value)
			if err != nil {
				return b, fmt.Errorf("failed to parse bbox: %v", err)
			}
			bbox = b
		}
	}

	return bbox, nil
}

func parseWord(wordSelection *goquery.Selection) (*OCRWord, error) {
	log.Info("Parsing OCR word")
	titleAttr := wordSelection.AttrOr("title", "")
	if titleAttr == "" {
		return nil, fmt.Errorf("missing title attribute in ocrx_word")
	}

	bbox, err := parseWordTitle(titleAttr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse word title: %v", err)
	}

	word := &OCRWord{
		Id:   wordSelection.AttrOr("id", ""),
		BBox: bbox,
		Word: strings.TrimSpace(wordSelection.Text()),
	}

	return word, nil
}

func parseWordTitle(title string) (bbox, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return bbox{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := bbox{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return bbox, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		if key == "bbox" {
			b, err := parseBBox(value)
			if err != nil {
				return b, fmt.Errorf("failed to parse bbox: %v", err)
			}
			bbox = b
		}
	}

	return bbox, nil
}
