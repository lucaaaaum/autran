# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

`autran` is a Go CLI tool that OCRs scanned PDFs (planned: convert them to EPUBs — see README). It shells out to external binaries rather than using Go OCR/PDF libraries directly.

## Environment

This project uses a Nix flake (`flake.nix`) to provide required native tools: `poppler-utils` (for `pdfimages`), `tesseract`, and `imagemagick` (for `convert`). Enter the dev shell before building or running:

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

The pipeline, driven from `main.go`, is:

1. **`cmd/tesseract`** (`TesseractClient`) — orchestrates the whole OCR flow for a PDF:
   - `ExtractImages()` shells out to `pdfimages` to dump every embedded image from the PDF into a temp dir, then builds an `Image` struct per file with orientation/script metadata read from `tesseract --psm 0 osd`.
   - For each `Image`, it iteratively corrects rotation (`tryFixingRotation`, up to 10 attempts): if OSD reports a confident non-zero rotation or a low script confidence, it calls `cmd/magick` to rotate the image, then re-runs OSD on the rotated copy. `Image.GetPath()` returns the rotated (`FixedPath`) version if one exists, otherwise the original.
   - `OCRImage()` runs `tesseract <path> - -l <language> hocr` to get the final OCR text (hOCR format) for an image.
2. **`cmd/magick`** — thin wrapper around ImageMagick's `convert -rotate <angle>` to produce a new rotated image file (named `<name>_rotated_<angle><ext>`), used by the tesseract package's rotation-fix loop.
3. **`cmd/utils`** — small shared helper (`GetFilenameWithoutExtension`).

All external process calls (`pdfimages`, `tesseract`, `convert`) are invoked via `os/exec`; there is no Go binding to poppler/tesseract/imagemagick. Note `.libshim/liblept.so` exists in the repo — check if/how it's wired in (e.g. via `LD_LIBRARY_PATH` or similar) before assuming standard system libs are sufficient outside the Nix shell.

`main.go` wires flags with `cobra`, validates the input is an existing `.pdf` file, creates a temp working dir (cleaned up via `defer os.RemoveAll`), then runs `ExtractImages` → `OCRImage` per image and prints the extracted text. EPUB generation from the OCR'd text is not yet implemented.
