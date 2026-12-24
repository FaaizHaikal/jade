package download

import (
	"io"
	"os"
)

type ProgressWriter struct {
	Writer  io.Writer
	Written int64
}

func NewProgressWriter(file *os.File, startByte int64) *ProgressWriter {
	return &ProgressWriter{
		Writer: io.NewOffsetWriter(file, startByte),
	}
}

func (w *ProgressWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	w.Written += int64(n)
	return n, err
}
