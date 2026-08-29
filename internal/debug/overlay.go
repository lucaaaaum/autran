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

var wordTypeColors = map[tesseract.WordType]color.RGBA{
	tesseract.WordTypeUnclassified: {R: 0x99, G: 0x99, B: 0x99, A: 0xff}, // gray
	tesseract.WordTypeHeader:       {R: 0xff, G: 0x88, B: 0x00, A: 0xff}, // orange
	tesseract.WordTypeBody:         {R: 0x00, G: 0xcc, B: 0xcc, A: 0xff}, // cyan
	tesseract.WordTypeFooter:       {R: 0x22, G: 0xaa, B: 0x22, A: 0xff}, // green
	tesseract.WordTypeUnknown:      {R: 0xff, G: 0x00, B: 0x00, A: 0xff}, // red
}

var wordTypeNames = map[tesseract.WordType]string{
	tesseract.WordTypeUnclassified: "unclassified",
	tesseract.WordTypeHeader:       "header",
	tesseract.WordTypeBody:         "body",
	tesseract.WordTypeFooter:       "footer",
	tesseract.WordTypeUnknown:      "unknown",
}

var wordTypeLegendOrder = []tesseract.WordType{
	tesseract.WordTypeUnclassified,
	tesseract.WordTypeHeader,
	tesseract.WordTypeBody,
	tesseract.WordTypeFooter,
	tesseract.WordTypeUnknown,
}

// RenderOverlay reads the image referenced by page.ImagePath, draws every
// word's bounding box colored by its WordType, and writes the result to
// outPath. A legend mapping each color to its WordType is painted in the
// top-left corner so the page is self-explanatory.
func RenderOverlay(page *tesseract.OCRPage, outPath string) error {
	src, err := loadImage(page.ImagePath)
	if err != nil {
		return fmt.Errorf("failed to load image %s: %v", page.ImagePath, err)
	}

	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Src)

	for _, area := range page.Areas {
		for _, paragraph := range area.Paragraphs {
			for _, line := range paragraph.Lines {
				for _, word := range line.Words {
					drawBox(dst, &word.BBox, wordTypeColors[word.Type])
				}
			}
		}
	}

	drawLegend(dst)

	out, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("failed to create output file %s: %v", outPath, err)
	}
	defer out.Close()

	return png.Encode(out, dst)
}

// drawLegend paints a color swatch plus label for every WordType in the
// top-left corner of the image.
func drawLegend(dst draw.Image) {
	const (
		swatchSize = 12
		rowHeight  = 16
		padding    = 6
	)

	for i, wordType := range wordTypeLegendOrder {
		c := wordTypeColors[wordType]
		y := padding + i*rowHeight
		fillBox(dst, padding, y, padding+swatchSize, y+swatchSize, c)
		drawStringAt(dst, wordTypeNames[wordType], padding+swatchSize+4, y+swatchSize-1, c)
	}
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

func fillBox(dst draw.Image, x0, y0, x1, y1 int, c color.Color) {
	for y := y0; y <= y1; y++ {
		drawHLine(dst, x0, x1, y, c)
	}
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
