package tesseract

import (
	"autran/internal/progress"
	"autran/internal/utils"
	"fmt"
	"math"
	"strconv"
	"strings"

	"charm.land/log/v2"
	"github.com/PuerkitoBio/goquery"
)

type OCRPage struct {
	Id         string
	ImagePath  string
	Resolution utils.Vector2D
	BBox       utils.Box
	Areas      []*OCRArea
}

type WordType int

const (
	WordTypeUnclassified WordType = iota
	WordTypeHeader
	WordTypeBody
	WordTypeFooter
	WordTypeUnknown
)

type OCRArea struct {
	Id         string
	BBox       utils.Box
	Paragraphs []*OCRParagraph
}

type OCRParagraph struct {
	Id       string
	Language string
	BBox     utils.Box
	Lines    []*OCRLine
}

type OCRLine struct {
	Id    string
	BBox  utils.Box
	Words []*OCRWord
}

type OCRWord struct {
	Id   string
	BBox utils.Box
	Word string
	Type WordType
}

func parseFromHTML(html string) (*OCRPage, error) {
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

func parsePageTitle(title string) (string, utils.Box, utils.Vector2D, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 3 {
		return "", utils.Box{}, utils.Vector2D{}, fmt.Errorf("invalid title format: %s", title)
	}

	path := ""
	bbox := utils.Box{}
	resolution := utils.Vector2D{}

	for _, element := range elements {
		keyAndValue := strings.SplitN(strings.TrimSpace(element), " ", 2)
		if len(keyAndValue) != 2 {
			return path, bbox, resolution, fmt.Errorf("invalid key-value pair in title: %s", element)
		}

		key := keyAndValue[0]
		value := keyAndValue[1]

		switch key {
		case "image":
			path = strings.Trim(value, `"`)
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

func parseBBox(bboxStr string) (utils.Box, error) {
	coords := strings.Split(bboxStr, " ")
	if len(coords) != 4 {
		return utils.Box{}, fmt.Errorf("invalid bbox format: %s", bboxStr)
	}

	var b utils.Box
	var err error
	b.Initial.X, err = strconv.ParseFloat(coords[0], 64)
	if err != nil {
		return utils.Box{}, fmt.Errorf("invalid initial X coordinate: %v", err)
	}
	b.Initial.Y, err = strconv.ParseFloat(coords[1], 64)
	if err != nil {
		return utils.Box{}, fmt.Errorf("invalid initial Y coordinate: %v", err)
	}
	b.Final.X, err = strconv.ParseFloat(coords[2], 64)
	if err != nil {
		return utils.Box{}, fmt.Errorf("invalid final X coordinate: %v", err)
	}
	b.Final.Y, err = strconv.ParseFloat(coords[3], 64)
	if err != nil {
		return utils.Box{}, fmt.Errorf("invalid final Y coordinate: %v", err)
	}

	return b, nil
}

func parseVector2D(vectorStr string) (utils.Vector2D, error) {
	coords := strings.Split(vectorStr, " ")
	if len(coords) != 2 {
		return utils.Vector2D{}, fmt.Errorf("invalid vector format: %s", vectorStr)
	}

	var v utils.Vector2D
	var err error
	v.X, err = strconv.ParseFloat(coords[0], 64)
	if err != nil {
		return utils.Vector2D{}, fmt.Errorf("invalid X coordinate: %v", err)
	}
	v.Y, err = strconv.ParseFloat(coords[1], 64)
	if err != nil {
		return utils.Vector2D{}, fmt.Errorf("invalid Y coordinate: %v", err)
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

	paragraphs := make([]*OCRParagraph, 0)
	areaSelection.Find("p.ocr_par").Each(func(i int, parSelection *goquery.Selection) {
		par, err := parseParagraph(parSelection)
		if err != nil {
			log.Errorf("failed to parse paragraph: %v", err)
			return
		}
		paragraphs = append(paragraphs, par)
	})

	area := &OCRArea{
		Id:         areaSelection.AttrOr("id", ""),
		BBox:       bbox,
		Paragraphs: paragraphs,
	}

	return area, nil
}

func parseAreaTitle(title string) (utils.Box, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return utils.Box{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := utils.Box{}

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

func parseParagraph(parSelection *goquery.Selection) (*OCRParagraph, error) {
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

	par := &OCRParagraph{
		Id:       parSelection.AttrOr("id", ""),
		Language: parSelection.AttrOr("lang", ""),
		BBox:     bbox,
		Lines:    lines,
	}

	return par, nil
}

func parseParagraphTitle(title string) (utils.Box, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return utils.Box{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := utils.Box{}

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

func parseLineTitle(title string) (utils.Box, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return utils.Box{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := utils.Box{}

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

func parseWordTitle(title string) (utils.Box, error) {
	elements := strings.Split(title, ";")
	if len(elements) < 1 {
		return utils.Box{}, fmt.Errorf("invalid title format: %s", title)
	}

	bbox := utils.Box{}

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

func (c *TesseractClient) classifyWords(pages []*OCRPage) {
	const (
		positionTau     = 0.08 // how quickly header confidence falls off from page edges
		positionFloor   = 0.2  // minimum positional multiplier so isolation alone can still flag a header
		headerThreshold = 0.6  // score above which a line is classified as a header/footer candidate
	)

	log.Infof("Classifying words in %d pages", len(pages))
	for pageNumber, page := range pages {
		log.Infof("Classifying words in page %d", pageNumber+1)

		pageLinesAndAmountOfWords := make(map[*OCRLine]int)
		for _, area := range page.Areas {
			for _, paragraph := range area.Paragraphs {
				for _, line := range paragraph.Lines {
					amountOfWords := amountOfWordsInLine(line)
					pageLinesAndAmountOfWords[line] = amountOfWords
				}
			}
		}

		for line := range pageLinesAndAmountOfWords {
			amountOfWordsNearby := 0
			nearbySelectionBox := &utils.Box{
				Initial: utils.Vector2D{
					X: page.BBox.Initial.X,
					Y: line.BBox.Initial.Y - page.BBox.Height()*0.1, // 10% of the page height above the line
				},
				Final: utils.Vector2D{
					X: page.BBox.Width(),
					Y: line.BBox.Final.Y + page.BBox.Height()*0.1, // 10% of the page height below the line
				},
			}

			for otherLine, amountOfWordsInOtherLine := range pageLinesAndAmountOfWords {
				if line == otherLine {
					continue
				}

				if otherLine.BBox.IsTouching(nearbySelectionBox) {
					amountOfWordsNearby += amountOfWordsInOtherLine
				}
			}
		}

		for _, area := range page.Areas {
			for _, paragraph := range area.Paragraphs {
				for _, line := range paragraph.Lines {
					isolation := 1.0

					normalizedLineHeight := line.BBox.Initial.Y / page.BBox.Height()
					d := math.Min(normalizedLineHeight, 1-normalizedLineHeight)
					positionWeight := math.Exp(-d / positionTau)

					probabilityOfBeingHeader := isolation * (positionFloor + (1-positionFloor)*positionWeight)

					if probabilityOfBeingHeader > headerThreshold {
						for _, word := range line.Words {
							word.Type = WordTypeHeader
							c.onProgress(progress.ProgressClassifyingWords, 1)
						}
					}
				}
			}
		}
	}
}

func amountOfWordsInLine(line *OCRLine) int {
	return len(line.Words)
}

func totalAmountOfWords(pages []*OCRPage) int {
	total := 0
	for _, page := range pages {
		for _, area := range page.Areas {
			for _, paragraph := range area.Paragraphs {
				for _, line := range paragraph.Lines {
					total += amountOfWordsInLine(line)
				}
			}
		}
	}
	return total
}
