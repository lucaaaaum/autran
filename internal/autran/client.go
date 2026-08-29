package autran

import (
	"autran/internal/books"
	"autran/internal/debug"
	"autran/internal/pdf"
	"autran/internal/progress"
	"autran/internal/tesseract"
	"autran/internal/utils"
	"fmt"
	"os"
	"path/filepath"

	"charm.land/log/v2"
)

const debugOverlayDir = "Overlays"

type AutranClient struct {
	progressCallback    func(progressType progress.ProgressType, amount int)
	adjustTotalCallback func(progressType progress.ProgressType, amount int)
}

func (c *AutranClient) SetProgressCallback(callback func(progressType progress.ProgressType, amount int)) {
	c.progressCallback = callback
}

func (c *AutranClient) SetAdjustTotalCallback(callback func(progressType progress.ProgressType, amount int)) {
	c.adjustTotalCallback = callback
}

func (c *AutranClient) PredictAmountOfSteps(pdfPath string) (map[progress.ProgressType](int), error) {
	progressMap := make(map[progress.ProgressType](int))

	pageCount, err := pdf.GetNumberOfPagesFromPDFFile(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get number of pages from PDF: %v", err)
	}

	progressMap[progress.ProgressExtractingImages] = pageCount
	progressMap[progress.ProgressFixingRotation] = pageCount

	amountOfStepsToExtractImages, err := tesseract.PredictAmountOfStepsToExtractImages(pageCount)
	if err != nil {
		return nil, fmt.Errorf("failed to predict amount of steps for Tesseract: %v", err)
	}
	progressMap[progress.ProgressExtractingImages] = amountOfStepsToExtractImages

	amountOfStepsToFixRotation, err := tesseract.PredictAmountOfStepsToFixRotation(pageCount)
	if err != nil {
		return nil, fmt.Errorf("failed to predict amount of steps for Tesseract: %v", err)
	}
	progressMap[progress.ProgressFixingRotation] = amountOfStepsToFixRotation

	amountOfStepsToOCR, err := tesseract.PredictAmountOfStepsToOCR(pageCount)
	if err != nil {
		return nil, fmt.Errorf("failed to predict amount of steps for Tesseract: %v", err)
	}
	progressMap[progress.ProgressOCRing] = amountOfStepsToOCR

	progressMap[progress.ProgressClassifyingWords] = 0

	return progressMap, nil
}

func (c *AutranClient) ExtractBook(pdfPath string, lang string, author string, title string) (*books.Book, error) {
	tmpDir, err := createTempDir(pdfPath)
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	imagePaths, err := pdf.ExtractImagesFromPDF(pdfPath, tmpDir)
	if err != nil {
		return nil, fmt.Errorf("failed to extract images from PDF: %v", err)
	}
	c.progressCallback(progress.ProgressExtractingImages, len(imagePaths))

	tesseractClient := c.getTesseractClient(pdfPath, tmpDir, lang)

	parsedPages, err := tesseractClient.OCR(imagePaths)
	if err != nil {
		return nil, fmt.Errorf("failed to extract text from PDF: %v", err)
	}

	if err := writeOCRPageOverlays(parsedPages); err != nil {
		log.Errorf("Failed to write OCR page overlays: %v", err)
	}

	book, err := books.FromOCRPages(parsedPages, title, author, nil)
	if err != nil {
		err = fmt.Errorf("failed to build book from OCR pages: %v", err)
		return nil, err
	}

	return book, nil
}

func writeOCRPageOverlays(pages []*tesseract.OCRPage) error {
	if err := os.MkdirAll(debugOverlayDir, 0755); err != nil {
		return err
	}

	for _, page := range pages {
		name := utils.GetFilenameWithoutExtension(page.ImagePath)
		path := filepath.Join(debugOverlayDir, fmt.Sprintf("%s_overlay.png", name))
		if err := debug.RenderOverlay(page, path); err != nil {
			return err
		}
	}

	return nil
}

func createTempDir(pdfPath string) (string, error) {
	pdfFileName := utils.GetFilenameWithoutExtension(pdfPath)
	tmpDir := filepath.Join(os.TempDir(), "autran", pdfFileName)
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create temporary directory: %v", err)
	}
	return tmpDir, nil
}

func (c *AutranClient) getTesseractClient(pdfPath string, tmpDir string, lang string) *tesseract.TesseractClient {
	tesseractClient := tesseract.NewTesseractClient(pdfPath, tmpDir, lang)
	tesseractClient.SetProgressCallback(func(progressType progress.ProgressType, amount int) {
		c.progressCallback(progressType, amount)
	})
	tesseractClient.SetAdjustTotalCallback(func(progressType progress.ProgressType, amount int) {
		if c.adjustTotalCallback != nil {
			c.adjustTotalCallback(progressType, amount)
		}
	})
	return tesseractClient
}
