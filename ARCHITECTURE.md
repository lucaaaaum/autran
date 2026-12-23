# Architecture

The sections up to [Design](#design) describe only what is implemented. [Design](#design) describes what is decided but not built yet; [ROADMAP.md](ROADMAP.md) lists every planned item, open questions included.

## Program

autran is a single command, built with cobra in `main.go`. `-i` takes the PDF and is required: without it autran prints its usage, and it fails when the file does not exist or does not end in `.pdf`. `-l` takes the Tesseract language code of the text (`por` by default). `-a` takes the author; without it, autran guesses the author from the pages, as [Book](#book) tells.

The book's name is the PDF's file name without its extension. It names the working directory, `<temp>/autran/<name>`, where the page images go and which autran does not remove, the cache of parsed pages, and the EPUB, `<name>.epub` in the working directory.

The work runs in a goroutine, while a Bubble Tea program shows its progress: a bar whose total, known before the work starts, is twelve steps per page (one to extract the image, at most ten to fix its rotation and one to read it), and the logs, which `charm.land/log/v2` writes through the TUI instead of stdout. When the work ends, autran prints that it is done and leaves; on an error, it prints the error and waits for `q`, `esc` or `ctrl+c`, which also stop it at any time.

## Pages

autran runs programs instead of linking libraries, each from its own package: `internal/pdf` runs `pdfinfo` for the page count and `pdfimages -all` to extract every image of the PDF, one per page in a scan; `internal/magick` runs ImageMagick's `convert -rotate`; `internal/tesseract` runs `tesseract`.

For each image, `TesseractClient.OCR` asks Tesseract's orientation and script detection (`--psm 0`) how the page is turned. When the orientation is not 0° and its confidence is at least 0.5, it rotates the image by the angle Tesseract suggests, into `<image>_rotated_<angle>`, and asks again, up to ten times; a page still turned after that stops the run. It then reads the upright image into hOCR, in the language `-l` gives.

`internal/tesseract`'s `ParseFromHTML` turns each page's hOCR into an `OCRPage`, with its image path, resolution and bounding box, holding `OCRArea`s, which hold `OCRParagraph`s (with their language), which hold `OCRLine`s, which hold `OCRWord`s. Every element keeps its hOCR id and bounding box, in `utils.Box`, made of two `utils.Vector2D` corners. An area that fails to parse is logged and left out.

Every parsed page is written as JSON to `OCRPages/<image name>.json`, in the working directory. A run that finds pages of the same book there (`OCRPages/<name>-*.json`) reads them, in file name order, and skips extraction, rotation and OCR altogether.

## Book

`internal/books` builds a `Book` (title, author, metadata and chapters of paragraphs) from the pages. The title is the book's name. Each page becomes a chapter, titled `Page N`, whose paragraphs are the hOCR paragraphs of the page, their lines joined by spaces. Headers, footers, page numbers and hyphenation stay in the text as Tesseract read them.

Without `-a`, `internal/epub`'s `ExtractAuthorFromOCRPages` counts the words that touch the top or bottom fifth of each page and takes the most frequent one as the author, logging every candidate.

`internal/epub` writes the `Book` with go-epub: the title, the author, and one section per chapter, its title as a heading and each non-empty paragraph as a `<p>`.

`internal/language` holds `BookGraph`, which counts how often each word follows another. Nothing uses it yet.

## Packaging and releases

The Nix package is a static Go binary wrapped so that `poppler-utils`, `tesseract` and `imagemagick` come first on its `PATH`; the binaries attached to each GitHub release are the unwrapped one, and need those programs installed. `nix/AGENTS.md` describes the flake, and the `release` skill (`.agents/skills/release/SKILL.md`) the branches, CI and releases.

## Design

Nothing is decided and unbuilt yet. The roadmap's `Decide:` items hold the ideas still open; when the user decides one, its design goes here until it is built.
