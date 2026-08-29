package progress

type ProgressType int

const (
	ProgressExtractingImages ProgressType = iota
	ProgressFixingRotation
	ProgressOCRing
	ProgressClassifyingWords
	ProgressExtractingChapters
	ProgressExtractingBookTitle
	ProgressExtractingAuthor
	ProgressExtractingMetadata
	ProgressGeneratingEPUB
)
