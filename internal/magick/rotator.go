package magick

import (
	"autran/internal/utils"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
)

func RotateImage(path string, angle int) (string, error) {
	outputPath := getOutputPath(path, angle)
	cmd := exec.Command("convert", path, "-rotate", strconv.Itoa(angle), outputPath)
	err := cmd.Run()
	return outputPath, err
}

func getOutputPath(originalPath string, angle int) string {
	fileName := utils.GetFilenameWithoutExtension(originalPath)
	extension := filepath.Ext(originalPath)
	outputName := fmt.Sprintf("%s_rotated_%d%s", fileName, angle, extension)
	outputDir := filepath.Dir(originalPath)
	return filepath.Join(outputDir, outputName)
}
