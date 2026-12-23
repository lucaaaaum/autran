# autran

CLI tool to OCR PDFs and convert them to epubs.

autran was made for old books that were never published digitally, whose only copy is a scan. Give it the scan as a PDF, and it reads every page with Tesseract and writes an EPUB.

## Status

autran is starting out. It already turns a scan into an EPUB, but the EPUB has one chapter per page, and the headers, footers, page numbers and hyphenation of the scan stay in the text. Detecting headers and footers is the work in progress, and [ROADMAP.md](ROADMAP.md) lists what comes next, open questions included.

## How it works

1. autran extracts the image of every page from the PDF.
2. It asks Tesseract how each page is turned, and rotates it upright.
3. It reads each page with Tesseract, keeping where every word sits on the page.
4. It builds the book from the pages, guesses the author when you don't give it, and writes the EPUB.

[ARCHITECTURE.md](ARCHITECTURE.md) has the whole design.

## Using it

```sh
nix run github:lucaaaaum/autran -- -i book.pdf -l por -a "Machado de Assis"
```

`-l` takes the Tesseract language code of the book (`por` by default), and `-a` the author. The EPUB is written to the working directory, named after the PDF.

## Building it

*Just use nix*:

```sh
nix build .#autran
```

`go build .` works too, as long as you have Go 1.26 and `pdfinfo`, `pdfimages` (both from poppler), `tesseract` and ImageMagick's `convert` on your `PATH`.

## Developing

`nix develop` (or direnv with `use flake`) gives Go, gopls, the programs autran runs and the rest of the tools. Run the tests with `go test ./...`, and `.github/scripts/coverage.sh` to measure the coverage.

Work for a version gathers in `release/vX.Y.Z` through pull requests; merging it into `main` tags the version and publishes the binaries.

## License

[MIT](LICENSE)
