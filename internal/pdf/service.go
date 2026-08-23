package pdf

import (
	"fmt"
	"os/exec"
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
