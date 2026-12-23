# Roadmap

## Foundations

### Releases

- [x] Release branches (`release/vX.Y.Z`, `hotfix/vX.Y.Z`) into `main`, the branch name being the version.
- [x] Nix flake with the Go dev shell and the `autran` package (static binary, wrapped with the programs it runs).
- [x] CI on every PR: `nix build` on `x86_64-linux` and `aarch64-linux`, `go vet` and the tests.
- [x] Release rules check on PRs into `main` and `support/vN`.
- [x] Release workflow: version tag and binaries on merge.

### Tests

- [ ] Small hOCR fixtures, written by hand or taken from books in the public domain.
- [ ] Every program (`pdfinfo`, `pdfimages`, `tesseract`, `convert`) run through a function the code takes as a parameter, so the tests pass fakes.
- [ ] At least 90% code coverage, required by CI on every pull request and before every release.

### Program

- [x] CLI on cobra: `-i` for the PDF, `-l` for Tesseract's language, `-a` for the author.
- [x] Progress bar and logs in a Bubble Tea TUI.
- [ ] `autran version`.
- [ ] `main` only calls `run` with what it takes from the process, and `run` returns errors instead of calling `log.Fatal`.
- [ ] Setting: where the cache of parsed pages goes.
- [ ] Setting: where the EPUB is written.
- [ ] Decide: split `internal/` into `domain`, `application` and `infra`, as in lum and ranka.
- [ ] Decide: autran as a library, with a thin CLI on top.

## Pages

- [x] Page count with `pdfinfo` and page images with `pdfimages`.
- [x] Rotation fixed with Tesseract's orientation detection and ImageMagick, up to 10 attempts per page.
- [x] OCR to hOCR, parsed into pages, areas, paragraphs, lines and words, each with its bounding box.
- [x] Parsed pages cached as JSON and reused by the next run on the same book.

## Headers and footers

- [ ] Merge the detection of the `language-analysis` branch, which marks the lines set apart by a large gap at the top and bottom of each page.
- [ ] Footers left out of the text, as headers are.
- [ ] Headers and footers found when the top or bottom area of the page holds more than three lines.
- [ ] Chapter titles and chapter openings no longer taken for headers.
- [ ] A set of pages marked by hand with their headers and footers, and a test that measures how many of them the detection gets right.
- [ ] Decide: detect headers and footers by what repeats across pages (similar text by edit distance, same position in the hOCR, page numbers that grow by one), with the gaps only breaking ties.
- [ ] Decide: a small classifier for the blocks of a page, trained apart, embedded with `go:embed` and run in Go.
- [ ] Decide: train and test on books from the Internet Archive, in the public domain and with their hOCR ready.

## Text

- [ ] Paragraphs that continue on the next page joined into one.
- [ ] Words hyphenated at the end of a line joined again.
- [ ] Decide: an optional LLM that corrects only the words of low confidence, keeping the original next to each correction.

## Book

- [x] Author guessed from the most frequent words in the top and bottom fifth of the pages, unless `-a` gives it.
- [ ] Title found in the pages, instead of the PDF's file name.
- [ ] Chapters found, each with its title, instead of one chapter per page.
- [x] EPUB written with go-epub, named after the PDF.

## Editing

- [ ] Decide: an intermediate JSON between reading the pages and writing the book (`autran analyze` and `autran build`), which a person can correct in between.
- [ ] Decide: a GUI, in Wails and Svelte, that edits that JSON.
- [ ] Decide: opt-in contributions of corrections and of the features of each block, never whole PDFs, and a PDF only when it is in the public domain.
