package fit

import (
	"bufio"
	"io"
)

// writeBuffer wraps an io.Writer with buffering, supporting WriteAt and Seek
// when the underlying writer implements those interfaces.
type writeBuffer struct {
	w *bufio.Writer
}

// newWriteBuffer creates a new buffered writer with the given buffer size.
// If size <= 0 or w is nil, returns w directly.
func newWriteBuffer(w io.Writer, size int) io.Writer {
	if size <= 0 || w == nil {
		return w
	}
	bw := bufio.NewWriterSize(w, size)
	switch wr := w.(type) {
	case io.WriteSeeker:
		return &writeSeeker{Writer: bw, Seeker: wr}
	case io.WriterAt:
		return &writerAt{Writer: bw, WriterAt: wr}
	default:
		return bw
	}
}

type writerAt struct {
	*bufio.Writer
	io.WriterAt
}

func (w *writerAt) WriteAt(p []byte, offset int64) (n int, err error) {
	if err = w.Writer.Flush(); err != nil {
		return
	}
	return w.WriterAt.WriteAt(p, offset)
}

type writeSeeker struct {
	*bufio.Writer
	io.Seeker
}

func (w *writeSeeker) Seek(offset int64, whence int) (n int64, err error) {
	if err = w.Writer.Flush(); err != nil {
		return
	}
	return w.Seeker.Seek(offset, whence)
}
