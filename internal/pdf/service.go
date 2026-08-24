package pdf

import (
	"autran/internal/utils"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

func GetNumberOfPagesFromPDFFile(pdfPath string) (int, error) {
	cmd := exec.Command("pdfinfo", pdfPath)
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	var numPages int
	lines := strings.SplitSeq(string(output), "\n")
	for line := range lines {
		if strings.HasPrefix(line, "Pages:") {
			fmt.Sscanf(line, "Pages: %d", &numPages)
			break
		}
	}

	return numPages, nil
}

func ExtractImagesFromPDF(pdfPath string, outputDir string) ([]string, error) {
	fileName := utils.GetFilenameWithoutExtension(pdfPath)
	prefix := filepath.Join(outputDir, fileName)

	cmd := exec.Command("pdfimages", "-all", "-print-filenames", pdfPath, prefix)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to extract images from PDF: %v", err)
	}

	var files []string
	lines := strings.SplitSeq(strings.TrimSpace(string(output)), "\n")
	for line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}

	if len(files) == 0 {
		return nil, errors.New("no images were extracted from the PDF")
	}

	return files, nil
}
