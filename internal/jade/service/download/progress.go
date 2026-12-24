package download

import (
	"io"
	"os"
)

type ProgressWriter struct {
	writer  io.Writer
	Written int64
	OnWrite func(n int64)
}

func NewProgressWriter(file *os.File, startByte int64) *ProgressWriter {
	return &ProgressWriter{
		writer: io.NewOffsetWriter(file, startByte),
	}
}

func (w *ProgressWriter) Write(p []byte) (int, error) {
	n, err := w.writer.Write(p)

	w.Written += int64(n)

	if n > 0 && w.OnWrite != nil {
		w.OnWrite(int64(n))
	}

	return n, err
}
