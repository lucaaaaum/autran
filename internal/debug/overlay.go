package debug

import (
	"autran/internal/tesseract"
	"autran/internal/utils"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var (
	colorArea      = color.RGBA{R: 0x33, G: 0x66, B: 0xff, A: 0xff} // blue
	colorParagraph = color.RGBA{R: 0x22, G: 0xaa, B: 0x22, A: 0xff} // green
	colorLine      = color.RGBA{R: 0xdd, G: 0xdd, B: 0x00, A: 0xff} // yellow
	colorWord      = color.RGBA{R: 0x00, G: 0xcc, B: 0xcc, A: 0xff} // cyan
	colorHeader    = color.RGBA{R: 0xff, G: 0x88, B: 0x00, A: 0xff} // orange
	colorText      = color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff} // red
)

// RenderOverlay reads the image referenced by page.ImagePath, draws the
// Area/Paragraph/Line/Word bounding boxes plus the recognized text on top of
// it, and writes the result to outPath. Each box is tagged with its type,
// and lines/words classified as headers are tagged and colored distinctly
// from regular body text.
func RenderOverlay(page *tesseract.OCRPage, outPath string) error {
	src, err := loadImage(page.ImagePath)
	if err != nil {
		return fmt.Errorf("failed to load image %s: %v", page.ImagePath, err)
	}

	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)

	for _, area := range page.Areas {
		drawBox(dst, &area.BBox, colorArea)
		drawLabelAtDepth(dst, area.BBox.Initial, "AREA", colorArea, 0)

		for _, paragraph := range area.Paragraphs {
			drawBox(dst, &paragraph.BBox, colorParagraph)
			drawLabelAtDepth(dst, paragraph.BBox.Initial, "PARAGRAPH", colorParagraph, 1)

			for _, line := range paragraph.Lines {
				lineColor, lineLabel := colorLine, "LINE"
				if isHeaderLine(line) {
					lineColor, lineLabel = colorHeader, "HEADER"
				}
				drawBox(dst, &line.BBox, lineColor)
				drawLabelAtDepth(dst, line.BBox.Initial, lineLabel, lineColor, 2)

				for _, word := range line.Words {
					wordColor, wordLabel := colorWord, "word"
					if word.Type == tesseract.WordTypeHeader {
						wordColor, wordLabel = colorHeader, "header"
					}
					drawBox(dst, &word.BBox, wordColor)
					drawText(dst, word.Word, &word.BBox, colorText)
					drawLabel(dst, utils.Vector2D{X: word.BBox.Initial.X, Y: word.BBox.Final.Y}, wordLabel, wordColor)
				}
			}
		}
	}

	out, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %s: %v", outPath, err)
	}
	defer out.Close()

	return png.Encode(out, dst)
}

// isHeaderLine reports whether a line was classified as a header, i.e. all
// of its words were tagged WordTypeHeader by ClassifyWords.
func isHeaderLine(line *tesseract.OCRLine) bool {
	if len(line.Words) == 0 {
		return false
	}
	for _, word := range line.Words {
		if word.Type != tesseract.WordTypeHeader {
			return false
		}
	}
	return true
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if strings.HasSuffix(strings.ToLower(path), ".png") {
		return png.Decode(f)
	}
	return jpeg.Decode(f)
}

func drawBox(dst draw.Image, box *utils.Box, c color.Color) {
	x0, y0 := int(box.Initial.X), int(box.Initial.Y)
	x1, y1 := int(box.Final.X), int(box.Final.Y)

	drawHLine(dst, x0, x1, y0, c)
	drawHLine(dst, x0, x1, y1, c)
	drawVLine(dst, x0, y0, y1, c)
	drawVLine(dst, x1, y0, y1, c)
}

func drawHLine(dst draw.Image, x0, x1, y int, c color.Color) {
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	for x := x0; x <= x1; x++ {
		dst.Set(x, y, c)
	}
}

func drawVLine(dst draw.Image, x, y0, y1 int, c color.Color) {
	if y0 > y1 {
		y0, y1 = y1, y0
	}
	for y := y0; y <= y1; y++ {
		dst.Set(x, y, c)
	}
}

func drawText(dst draw.Image, text string, box *utils.Box, c color.Color) {
	if text == "" {
		return
	}

	drawStringAt(dst, text, int(box.Initial.X), int(box.Initial.Y)-2, c)
}

// drawLabel writes a type tag just below-right of the given point, in the
// same color as the box it identifies.
func drawLabel(dst draw.Image, at utils.Vector2D, label string, c color.Color) {
	drawStringAt(dst, label, int(at.X)+2, int(at.Y)+11, c)
}

// drawLabelAtDepth is drawLabel with the vertical position staggered by
// nesting depth (0 = area, 1 = paragraph, 2 = line), so labels for boxes
// that share the same top-left corner (very common, since a paragraph
// often starts exactly where its area does) don't render on top of
// each other.
func drawLabelAtDepth(dst draw.Image, at utils.Vector2D, label string, c color.Color, depth int) {
	drawStringAt(dst, label, int(at.X)+2, int(at.Y)+11+depth*12, c)
}

func drawStringAt(dst draw.Image, text string, x, y int, c color.Color) {
	d := &font.Drawer{
		Dst:  dst,
		Src:  image.NewUniform(c),
		Face: basicfont.Face7x13,
		Dot: fixed.Point26_6{
			X: fixed.I(x),
			Y: fixed.I(y),
		},
	}
	d.DrawString(text)
}
