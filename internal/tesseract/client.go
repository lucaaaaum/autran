package tesseract

import (
	"autran/internal/magick"
	"autran/internal/pdf"
	"autran/internal/progress"
	"bufio"
	"fmt"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"charm.land/log/v2"
)

type TesseractClient struct {
	pdfPath       string
	tmpDir        string
	language      string
	onProgress    func(progressType progress.ProgressType, amount int)
	onAdjustTotal func(progressType progress.ProgressType, amount int)
}

func NewTesseractClient(pdfPath string, tmpDir string, language string) *TesseractClient {
	return &TesseractClient{
		pdfPath:       pdfPath,
		tmpDir:        tmpDir,
		language:      language,
		onAdjustTotal: func(progressType progress.ProgressType, amount int) {},
	}
}

func (c *TesseractClient) SetProgressCallback(callback func(progressType progress.ProgressType, amount int)) {
	c.onProgress = callback
}

func (c *TesseractClient) SetAdjustTotalCallback(callback func(progressType progress.ProgressType, amount int)) {
	c.onAdjustTotal = callback
}

func (c *TesseractClient) PredictedAmountOfSteps() (int, error) {
	amountOfPages, err := pdf.GetNumberOfPagesFromPDFFile(c.pdfPath)
	if err != nil {
		return 0, fmt.Errorf("failed to get number of pages from PDF: %v", err)
	}

	return amountOfPages * 12, nil
}

func PredictAmountOfStepsToExtractImages(pageCount int) (int, error) {
	return pageCount, nil
}

func PredictAmountOfStepsToFixRotation(pageCount int) (int, error) {
	return pageCount * 10, nil
}

func PredictAmountOfStepsToOCR(pageCount int) (int, error) {
	return pageCount, nil
}

func (c *TesseractClient) OCR(imagePaths []string) ([]*OCRPage, error) {
	var pages []*OCRPage
	for _, file := range imagePaths {
		log.Infof("Extracted image: %s", file)
		image, err := toImage(file)
		if err != nil {
			return nil, fmt.Errorf("failed to extract metadata from image %s: %v", file, err)
		}
		c.onProgress(progress.ProgressExtractingImages, 1)

		amount, err := c.tryFixingRotation(image)
		if err != nil {
			return nil, fmt.Errorf("failed to fix rotation for image %s: %v", file, err)
		}
		amountLeft := 10 - amount
		c.onProgress(progress.ProgressFixingRotation, amountLeft)

		text, err := c.ocrImage(image)
		if err != nil {
			return nil, fmt.Errorf("failed to perform OCR on image %s: %v", file, err)
		}

		page, err := parseFromHTML(text)
		if err != nil {
			return nil, fmt.Errorf("failed to parse OCR data from HTML for image %s: %v", file, err)
		}

		pages = append(pages, page)
		c.onProgress(progress.ProgressOCRing, 1)
	}

	c.onAdjustTotal(progress.ProgressClassifyingWords, totalAmountOfWords(pages))
	c.classifyWords(pages)

	return pages, nil
}

func toImage(imagePath string) (*Image, error) {
	cmd := exec.Command("tesseract", imagePath, "-", "--psm", "0", "osd")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to run tesseract on image %s: %v", imagePath, err)
	}
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	info := Image{
		Path: imagePath,
	}
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "Orientation in degrees:") {
			strippedLine := strings.TrimSpace(strings.TrimPrefix(line, "Orientation in degrees:"))
			value, err := strconv.Atoi(strippedLine)
			if err != nil {
				return nil, fmt.Errorf("failed to parse orientation value: %v", err)
			}
			info.Orientation = value
		} else if strings.HasPrefix(line, "Rotate:") {
			strippedLine := strings.TrimSpace(strings.TrimPrefix(line, "Rotate:"))
			value, err := strconv.Atoi(strippedLine)
			if err != nil {
				return nil, fmt.Errorf("failed to parse rotate value: %v", err)
			}
			info.Rotate = value
		} else if strings.HasPrefix(line, "Orientation confidence:") {
			strippedLine := strings.TrimSpace(strings.TrimPrefix(line, "Orientation confidence:"))
			value, err := strconv.ParseFloat(strippedLine, 32)
			if err != nil {
				return nil, fmt.Errorf("failed to parse orientation confidence value: %v", err)
			}
			info.OrientationConfidence = float32(value)
		} else if strings.HasPrefix(line, "Script:") {
			strippedLine := strings.TrimSpace(strings.TrimPrefix(line, "Script:"))
			info.Script = strippedLine
		} else if strings.HasPrefix(line, "Script confidence:") {
			strippedLine := strings.TrimSpace(strings.TrimPrefix(line, "Script confidence:"))
			value, err := strconv.ParseFloat(strippedLine, 32)
			if err != nil {
				return nil, fmt.Errorf("failed to parse script confidence value: %v", err)
			}
			info.ScriptConfidence = float32(value)
		}
	}
	return &info, nil
}

func (c *TesseractClient) tryFixingRotation(image *Image) (int, error) {
	for i := range 10 {
		if !needsToFixRotation(image) {
			log.Infof("No rotation fix needed for image: %s", image.Path)
			return i, nil
		}

		log.Infof("Attempt %v at fixing rotation for image: %s", i, image.Path)

		rotatedPath, err := magick.RotateImage(image.GetPath(), image.Rotate)
		if err != nil {
			return 0, fmt.Errorf("failed to rotate image %s: %v", image.Path, err)
		}

		rotatedImage, err := toImage(rotatedPath)
		if err != nil {
			return 0, fmt.Errorf("failed to extract metadata from rotated image %s: %v", rotatedPath, err)
		}

		image.FixedPath = rotatedPath
		image.Orientation = rotatedImage.Orientation
		image.Rotate = rotatedImage.Rotate
		image.OrientationConfidence = rotatedImage.OrientationConfidence
		image.Script = rotatedImage.Script
		image.ScriptConfidence = rotatedImage.ScriptConfidence

		c.onProgress(progress.ProgressFixingRotation, 1)
	}

	return 0, fmt.Errorf("failed to fix rotation for image %s after multiple attempts", image.Path)
}

func needsToFixRotation(info *Image) bool {
	return info.Orientation != 0
}

func (c *TesseractClient) ocrImage(image *Image) (string, error) {
	path := image.GetPath()
	cmd := exec.Command("tesseract", path, "-", "-l", c.language, "hocr")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to run tesseract OCR on image %s: %v", path, err)
	}

	return string(out), nil
}

func (c *TesseractClient) classifyWords(pages []*OCRPage) {
	const (
		edgeBand        = 0.3
		heightGapFactor = 2.0
		maxRunLines     = 3
	)

	log.Infof("Classifying words in %d pages", len(pages))
	for pageNumber, page := range pages {
		log.Infof("Classifying words in page %d", pageNumber+1)

		for _, column := range groupAreasIntoColumns(page.Areas) {
			lines := flattenAndSortLines(column)
			if len(lines) == 0 {
				continue
			}

			gaps := lineGaps(lines)

			topNormalizedY := lines[0].BBox.Initial.Y / page.BBox.Height()
			bottomNormalizedY := lines[len(lines)-1].BBox.Final.Y / page.BBox.Height()

			topArea, bottomArea := edgeAreas(column)

			headerRunEnd := -1
			if topNormalizedY < edgeBand && areaLineCount(topArea) <= maxRunLines {
				headerRunEnd = findRunBoundary(lines, gaps, heightGapFactor, maxRunLines, false)
			}

			footerRunStart := len(lines)
			if bottomNormalizedY > 1-edgeBand && areaLineCount(bottomArea) <= maxRunLines {
				footerRunStart = findRunBoundary(lines, gaps, heightGapFactor, maxRunLines, true)
			}
			if footerRunStart <= headerRunEnd {
				footerRunStart = len(lines)
			}

			for i, line := range lines {
				wordType := WordTypeBody
				if i <= headerRunEnd {
					wordType = WordTypeHeader
				} else if i >= footerRunStart {
					wordType = WordTypeFooter
				}

				log.Debugf("page %d line %q: gap-before=%.1f gap-after=%.1f height=%.1f type=%v", pageNumber+1, lineText(line), gapBefore(gaps, i), gapAfter(gaps, i), line.BBox.Height(), wordType)

				for _, word := range line.Words {
					word.Type = wordType
					c.onProgress(progress.ProgressClassifyingWords, 1)
				}
			}
		}
	}
}

func groupAreasIntoColumns(areas []*OCRArea) [][]*OCRArea {
	sorted := append([]*OCRArea(nil), areas...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].BBox.Initial.X < sorted[j].BBox.Initial.X
	})

	var columns [][]*OCRArea
	var columnMaxX []float64
	for _, area := range sorted {
		placed := false
		for i, maxX := range columnMaxX {
			if area.BBox.Initial.X <= maxX {
				columns[i] = append(columns[i], area)
				if area.BBox.Final.X > maxX {
					columnMaxX[i] = area.BBox.Final.X
				}
				placed = true
				break
			}
		}
		if !placed {
			columns = append(columns, []*OCRArea{area})
			columnMaxX = append(columnMaxX, area.BBox.Final.X)
		}
	}
	return columns
}

func flattenAndSortLines(areas []*OCRArea) []*OCRLine {
	var lines []*OCRLine
	for _, area := range areas {
		for _, paragraph := range area.Paragraphs {
			lines = append(lines, paragraph.Lines...)
		}
	}
	sort.Slice(lines, func(i, j int) bool {
		return lines[i].BBox.Initial.Y < lines[j].BBox.Initial.Y
	})
	return lines
}

func edgeAreas(areas []*OCRArea) (top *OCRArea, bottom *OCRArea) {
	top, bottom = areas[0], areas[0]
	for _, area := range areas[1:] {
		if area.BBox.Initial.Y < top.BBox.Initial.Y {
			top = area
		}
		if area.BBox.Final.Y > bottom.BBox.Final.Y {
			bottom = area
		}
	}
	return top, bottom
}

func areaLineCount(area *OCRArea) int {
	count := 0
	for _, paragraph := range area.Paragraphs {
		count += len(paragraph.Lines)
	}
	return count
}

func lineGaps(lines []*OCRLine) []float64 {
	if len(lines) < 2 {
		return nil
	}
	gaps := make([]float64, len(lines)-1)
	for i := 0; i < len(lines)-1; i++ {
		gaps[i] = lines[i+1].BBox.Initial.Y - lines[i].BBox.Final.Y
	}
	return gaps
}

func findRunBoundary(lines []*OCRLine, gaps []float64, heightGapFactor float64, maxRunLines int, fromEnd bool) int {
	limit := maxRunLines - 1
	if !fromEnd {
		for i, gap := range gaps {
			if i > limit {
				break
			}
			if gap > localReferenceHeight(lines, i)*heightGapFactor {
				return i
			}
		}
		return -1
	}

	for i := len(gaps) - 1; i >= 0 && i >= len(gaps)-1-limit; i-- {
		if gaps[i] > localReferenceHeight(lines, i)*heightGapFactor {
			return i + 1
		}
	}
	return len(gaps) + 1
}

func localReferenceHeight(lines []*OCRLine, i int) float64 {
	return math.Min(lines[i].BBox.Height(), lines[i+1].BBox.Height())
}

func gapBefore(gaps []float64, index int) float64 {
	if index == 0 || index-1 >= len(gaps) {
		return -1
	}
	return gaps[index-1]
}

func gapAfter(gaps []float64, index int) float64 {
	if index >= len(gaps) {
		return -1
	}
	return gaps[index]
}

func lineText(line *OCRLine) string {
	words := make([]string, len(line.Words))
	for i, word := range line.Words {
		words[i] = word.Word
	}
	return strings.Join(words, " ")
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
