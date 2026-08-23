package tesseract

type Image struct {
	Path                  string
	FixedPath             string
	Orientation           int
	Rotate                int
	OrientationConfidence float32
	Script                string
	ScriptConfidence      float32
}

func (i *Image) GetPath() string {
	if i.FixedPath != "" {
		return i.FixedPath
	}
	return i.Path
 }
