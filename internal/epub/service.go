package epub

import (
	"autran/internal/tesseract"
	"autran/internal/utils"

	"charm.land/log/v2"
)

func ExtractAuthorFromOCRPages(ocrPages []*tesseract.OCRPage) (string, error) {
	candidates := make(map[string]int)

	for _, page := range ocrPages {
		candidatesFromPage, err := extractCandidatesFromPage(page)
		if err != nil {
			return "", err
		}
		for _, candidate := range candidatesFromPage {
			candidates[candidate]++
		}
	}

	mostFrequentCandidate := ""
	mostFrequentCandidateCount := 0
	for candidate, candidateCount := range candidates {
		if candidateCount > mostFrequentCandidateCount {
			mostFrequentCandidate = candidate
			mostFrequentCandidateCount = candidateCount
		}
		log.Infof("Candidate: %s, Count: %d", candidate, candidateCount)
	}


	return mostFrequentCandidate, nil
}

func extractCandidatesFromPage(page *tesseract.OCRPage) ([]string, error) {
	headerBox, err := extractHeaderBox(page)
	if err != nil {
		return nil, err
	}

	footerBox, err := extractFooterBox(page)
	if err != nil {
		return nil, err
	}

	candidates := make([]string, 0)
	for _, area := range page.Areas {
		wordsInsideHeader, err := extractWordsInsideBox(area, headerBox)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, wordsInsideHeader...)

		wordsInsideFooter, err := extractWordsInsideBox(area, footerBox)
		if err != nil {
			return nil, err
		}
		candidates = append(candidates, wordsInsideFooter...)
	}
	return candidates, nil
}

func extractHeaderBox(page *tesseract.OCRPage) (*utils.Box, error) {
	headerHeight := page.BBox.Height() * 0.2 // 20% of the page height
	return page.BBox.GetSubBox(utils.ZeroVector(), utils.Vector2D{X: page.BBox.Width(), Y: headerHeight})
}

func extractWordsInsideBox(area *tesseract.OCRArea, box *utils.Box) ([]string, error) {
	wordsInsideBox := make([]string, 0)
	for _, paragraph := range area.Paragraphs {
		if !paragraph.BBox.IsTouching(box) {
			continue
		}

		for _, line := range paragraph.Lines {
			if !line.BBox.IsTouching(box) {
				continue
			}

			for _, word := range line.Words {
				if !word.BBox.IsTouching(box) {
					continue
				}

				wordsInsideBox = append(wordsInsideBox, word.Word)
			}
		}
	}

	return wordsInsideBox, nil
}

func extractFooterBox(page *tesseract.OCRPage) (*utils.Box, error) {
	footerHeight := page.BBox.Height() * 0.2 // 20% of the page height
	return page.BBox.GetSubBox(utils.Vector2D{X: 0, Y: page.BBox.Height() - footerHeight}, utils.Vector2D{X: page.BBox.Width(), Y: page.BBox.Height()})
}
