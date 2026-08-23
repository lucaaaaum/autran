package tesseract

import (
	"autran/internal/magick"
	"autran/internal/utils"
	"bufio"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/log/v2"
)

type ProgressType int
const (
	ProgressExtractingImages ProgressType = iota
	ProgressExtractingText
)

type TesseractClient struct {
	pdfPath    string
	tmpDir     string
	language   string
	onProgress func(progressType ProgressType)
}

func NewTesseractClient(pdfPath string, tmpDir string, language string) *TesseractClient {
	return &TesseractClient{
		pdfPath:  pdfPath,
		tmpDir:   tmpDir,
		language: language,
	}
}

func (c *TesseractClient) SetProgressCallback(callback func(progressType ProgressType)) {
	c.onProgress = callback
}

func (c *TesseractClient) ExtractImages() ([]*Image, error) {
	files, err := c.extractImagesFromPDF()
	if err != nil {
		return nil, err
	}

	var images []*Image
	for _, file := range files {
		log.Infof("Extracted image: %s", file)
		image, err := toImage(file)
		if err != nil {
			return nil, fmt.Errorf("failed to extract metadata from image %s: %v", file, err)
		}

		err = tryFixingRotation(image)
		if err != nil {
			return nil, fmt.Errorf("failed to fix rotation for image %s: %v", file, err)
		}

		images = append(images, image)
		c.onProgress(ProgressExtractingImages)
	}

	return images, nil
}

func (c *TesseractClient) extractImagesFromPDF() ([]string, error) {
	fileName := utils.GetFilenameWithoutExtension(c.pdfPath)
	prefix := filepath.Join(c.tmpDir, fileName)

	cmd := exec.Command("pdfimages", "-all", "-print-filenames", c.pdfPath, prefix)
	err := cmd.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to extract images from PDF: %v", err)
	}

	files, err := filepath.Glob(prefix + "*")
	if err != nil {
		return nil, fmt.Errorf("failed to list extracted images: %v", err)
	}

	if len(files) == 0 {
		return nil, errors.New("no images were extracted from the PDF")
	}

	return files, nil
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

func tryFixingRotation(image *Image) error {
	for range 10 {
		if !needsToFixRotation(image) {
			log.Infof("No rotation fix needed for image: %s", image.Path)
			return nil
		}

		log.Infof("Fixing rotation for image: %s", image.Path)

		rotatedPath, err := magick.RotateImage(image.Path, image.Rotate)
		if err != nil {
			return fmt.Errorf("failed to rotate image %s: %v", image.Path, err)
		}

		rotatedImage, err := toImage(rotatedPath)
		if err != nil {
			return fmt.Errorf("failed to extract metadata from rotated image %s: %v", rotatedPath, err)
		}

		image.FixedPath = rotatedPath
		image.Orientation = rotatedImage.Orientation
		image.Rotate = rotatedImage.Rotate
		image.OrientationConfidence = rotatedImage.OrientationConfidence
		image.Script = rotatedImage.Script
		image.ScriptConfidence = rotatedImage.ScriptConfidence
	}

	return fmt.Errorf("failed to fix rotation for image %s after multiple attempts", image.Path)
}

func needsToFixRotation(info *Image) bool {
	return (info.Orientation != 0 && info.OrientationConfidence >= 0.5) || (info.ScriptConfidence <= 0.5)
}

func (c *TesseractClient) OCRImage(image *Image) (string, error) {
	path := image.GetPath()
	cmd := exec.Command("tesseract", path, "-", "-l", c.language, "hocr")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to run tesseract OCR on image %s: %v", path, err)
	}

	return string(out), nil
}
