# Source layout

`main.go` wires the packages under `internal/`, one per concern:

- `pdf`: reads a PDF's page count with `pdfinfo` and extracts its page images with `pdfimages`.
- `magick`: rotates an image with ImageMagick.
- `tesseract`: `TesseractClient` runs the OCR of a whole PDF (images, rotation, text) and reports its progress through a callback; `ocr.go` parses Tesseract's hOCR into `OCRPage`, `OCRArea`, `OCRParagraph`, `OCRLine` and `OCRWord`, each with its bounding box.
- `books`: `Book`, `Chapter` and `Paragraph`, built from the OCR pages.
- `epub`: writes a `Book` as an EPUB with go-epub, and guesses the author from the OCR pages.
- `language`: `BookGraph`, which counts which word follows which. Nothing uses it yet.
- `tui`: the Bubble Tea model that shows the progress bar and the logs.
- `utils`: geometry (`Vector2D`, `Box`) and path helpers.

Only `pdf`, `magick` and `tesseract` run programs, and each one only its own: when autran needs something new from one of them, add it to its package, and name the function after what autran wants (`ExtractImagesFromPDF`), never after a command or flag. Every program is called through `os/exec`; none of them has a Go binding here.

Progress reaches the TUI through callbacks and `tea.Program.Send`, never through return values, so the OCR runs in its own goroutine while the TUI draws. Logs go through `charm.land/log/v2`, whose output `main.go` routes into the TUI.

The layout is older than the conventions of lum and ranka, which split `internal/` into `domain`, `application` and `infra`; the roadmap holds that move as an open decision. Until the user decides it, keep new code in the package of its concern.
