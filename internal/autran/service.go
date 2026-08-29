package autran

import (
	"autran/internal/books"
	"autran/internal/pdf"
	"autran/internal/progress"
	"autran/internal/tesseract"
	"fmt"

	"charm.land/log/v2"
)

type AutranClient struct {
	progressCallback func(progressType progress.ProgressType, amount int)
}

func (c *AutranClient) SetProgressCallback(callback func(progressType progress.ProgressType, amount int)) {
	c.progressCallback = callback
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

	return progressMap, nil
}

func (c *AutranClient) ExtractBook(pdfPath string, tmpDir string, lang string, author string, title string) (*books.Book, error) {
	tesseractClient := tesseract.NewTesseractClient(pdfPath, tmpDir, lang)
	tesseractClient.SetProgressCallback(func(progressType progress.ProgressType, amount int) {
		c.progressCallback(progressType, amount)
	})
	texts, err := tesseractClient.OCR()
	if err != nil {
		return nil, fmt.Errorf("failed to extract text from PDF: %v", err)
	}

	parsedPages := make([]*tesseract.OCRPage, 0, len(texts))
	for _, text := range texts {
		parsedPage, err := tesseract.ParseFromHTML(text)
		if err != nil {
			err = fmt.Errorf("failed to parse OCR data from HTML: %v", err)
			return nil, err
		}
		log.Infof("Parsed OCR page with ID: %s", parsedPage.Id)

		parsedPages = append(parsedPages, parsedPage)
	}

	tesseract.ClassifyWords(parsedPages)

	book, err := books.FromOCRPages(parsedPages, title, author, nil)
	if err != nil {
		err = fmt.Errorf("failed to build book from OCR pages: %v", err)
		return nil, err
	}

	return book, nil
}
