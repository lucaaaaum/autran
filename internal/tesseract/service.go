package tesseract

import (
	"autran/internal/magick"
	"autran/internal/pdf"
	"autran/internal/progress"
	"bufio"
	"fmt"
	"os/exec"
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

	// Each page will have three steps: extracting images, fixing rotation and extracting text
	// On the worst case scenario, it'll take 10 steps to fix the rotation of each image, so we multiply by 10 for the worst case scenario
	return amountOfPages * 12, nil
}

func PredictAmountOfStepsToExtractImages(pageCount int) (int, error) {
	// Each page will have one step to extract images
	return pageCount, nil
}

func PredictAmountOfStepsToFixRotation(pageCount int) (int, error) {
	// Each page will have one step to fix rotation, but on the worst case scenario, it'll take 10 steps to fix the rotation of each image, so we multiply by 10 for the worst case scenario
	return pageCount * 10, nil
}

func PredictAmountOfStepsToOCR(pageCount int) (int, error) {
	// Each page will have one step to extract text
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
