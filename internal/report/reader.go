package report

import (
	"io"
	"os"
)

type FileReader interface {
	Open(string) (io.ReadCloser, error)
}

type OSReader struct{}

func (OSReader) Open(path string) (io.ReadCloser, error) { return os.Open(path) }
