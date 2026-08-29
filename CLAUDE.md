# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`autran` is a Go CLI tool that OCRs scanned PDFs (planned: convert them to EPUBs — see README). It shells out to external binaries rather than using Go OCR/PDF libraries directly, and renders live progress via a Bubble Tea TUI.

## Code style

Never add code comments.

## Environment

This project uses a Nix flake (`flake.nix`) to provide required native tools: `poppler-utils` (for `pdfinfo`/`pdfimages`), `tesseract`, and `imagemagick` (for `convert`). Enter the dev shell before building or running:

```
nix develop
```

(`.envrc` also enables this automatically via direnv — `use flake`.)

## Common commands

```
go build ./...        # build everything
go run . -i <file.pdf> [-l <lang>]   # run the CLI directly
go vet ./...
```

There are currently no automated tests in the repo.

CLI flags: `-i/--input` (path to PDF, required), `-l/--language` (Tesseract language code, default `por`).

## Architecture

Code lives under `internal/` (previously `cmd/` — the package layout was reorganized). The pipeline, driven from `main.go`, is:

1. **`internal/pdf`** — `GetNumberOfPagesFromPDFFile()` shells out to `pdfinfo` to read the page count; `ExtractImagesFromPDF()` shells out to `pdfimages -all -print-filenames` to dump every embedded image from the PDF into a temp dir.
2. **`internal/tesseract`** (`TesseractClient`) — orchestrates the whole OCR flow:
   - `PredictedAmountOfSteps()` estimates total progress units (`pages * 12`: 1 for image extraction + up to 10 rotation-fix attempts + 1 for text extraction, per page) so the TUI progress bar has a denominator up front.
   - `OCR()` extracts images via `internal/pdf`, then for each image builds an `Image` struct (`toImage`) from `tesseract --psm 0 osd` output (orientation, rotate angle, orientation/script confidence).
   - `tryFixingRotation` iteratively corrects rotation (up to 10 attempts): if `needsToFixRotation` (non-zero orientation with confidence ≥ 0.5, or script confidence ≤ 0.5), it calls `internal/magick` to rotate the image, then re-runs OSD on the rotated copy. `Image.GetPath()` returns the rotated (`FixedPath`) version if one exists, otherwise the original.
   - `ocrImage()` runs `tesseract <path> - -l <language> hocr` to get the final OCR text (hOCR format) for an image.
   - Progress is reported via a callback (`SetProgressCallback`, `ProgressType` enum: `ProgressExtractingImages`, `ProgressFixingRotation`, `ProgressExtractingText`) rather than returned synchronously, so callers can drive a UI in real time.
3. **`internal/magick`** — thin wrapper around ImageMagick's `convert -rotate <angle>` to produce a new rotated image file (named `<name>_rotated_<angle><ext>`), used by the tesseract package's rotation-fix loop.
4. **`internal/tui`** — a Bubble Tea (`charm.land/bubbletea/v2` + `charm.land/bubbles/v2/progress`) model that renders a progress bar driven by `ProgressMsg`, prints log lines via `LogMsg`/`LogWriter` (an `io.Writer` adapter so `charm.land/log/v2` output routes through the TUI instead of stdout), and quits on `DoneMsg` or `ctrl+c`/`q`/`esc`.
5. **`internal/utils`** — small shared helper (`GetFilenameWithoutExtension`).

All external process calls (`pdfinfo`, `pdfimages`, `tesseract`, `convert`) are invoked via `os/exec`; there is no Go binding to poppler/tesseract/imagemagick.

`main.go` wires flags with `cobra`, validates the input is an existing `.pdf` file, gets the page count, creates a temp working dir (cleaned up via `defer os.RemoveAll`), builds a `TesseractClient`, starts the Bubble Tea program, and runs `client.OCR()` in a goroutine that streams progress/log messages into the TUI via `p.Send(...)`. Extracted OCR text is currently only logged, not written anywhere. EPUB generation from the OCR'd text is not yet implemented.
