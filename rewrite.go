package lines

import (
	"bytes"
	"errors"
	"io"
)

// ErrDrop is returned by a [WriterFunc] to indicate
// that the current line should be removed.
var ErrDrop = errors.New("drop line")

// Append writes the given lines to w.
// [EOL] is prepended to each line before it's written.
func Append[T Text](w io.Writer, lines ...T) (n int, err error) {
	for _, line := range lines {
		if _, err = io.WriteString(w, EOL); err != nil {
			return n, err
		}
		n += len(EOL)
		nn, err := w.Write(toBytes(line))
		n += nn
		if err != nil {
			return n, err
		}
	}
	return n, nil
}

// Join concatenates lines with [EOL] between them.
func Join[T Text](lines ...T) T {
	if len(lines) == 0 {
		var zero T
		return zero
	}
	var buf bytes.Buffer
	for i, line := range lines {
		if i > 0 {
			buf.WriteString(EOL)
		}
		buf.Write(toBytes(line))
	}
	return fromBytes[T](buf.Bytes())
}

// WriterFunc is called for each line during [Transform] or [Rewrite].
// Write to w to output the transformed line content.
// Return [ErrDrop] to remove the line entirely.
type WriterFunc func(w io.Writer, line *Line) error

// lineWriter prepends EOL before each line after the first output line.
type lineWriter struct {
	linesWritten int
	written      int
	writer       io.Writer
}

func (lw *lineWriter) Write(p []byte) (n int, err error) {
	if lw.written == 0 && lw.linesWritten > 0 {
		if _, err = io.WriteString(lw.writer, EOL); err != nil {
			return 0, err
		}
		lw.written += len(EOL)
	}
	n, err = lw.writer.Write(p)
	lw.written += n
	return
}

// Transform applies fn to each line from src and writes results to dst.
// Return [ErrDrop] from fn to skip a line.
// Lines are processed in a streaming fashion without buffering the entire
// file, making it suitable for large files. The caller is responsible for
// positioning src (e.g., seek to start if needed) before calling.
func Transform(src io.Reader, dst io.Writer, fn WriterFunc) error {
	w := &lineWriter{writer: dst}
	for line, err := range All(src) {
		if err != nil {
			return err
		}
		w.written = 0
		if err := fn(w, line); err == ErrDrop {
			continue
		} else if err != nil {
			return err
		}
		if w.written > 0 {
			w.linesWritten++
		}
	}
	return nil
}

// Truncator is an [io.ReadWriteSeeker] that can be truncated.
// [*os.File] satisfies this interface.
type Truncator interface {
	io.ReadWriteSeeker
	Truncate(n int64) error
}

// Rewrite applies fn to each line in src, modifying the file in place.
// Return [ErrDrop] from fn to remove a line.
//
// The entire transformed content is buffered in memory before writing back
// to ensure atomicity. For large files, consider using [Transform] with a
// temporary file instead.
func Rewrite(src Truncator, fn WriterFunc) error {
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return err
	}
	var buf bytes.Buffer
	lw := &lineWriter{writer: &buf}

	for line, err := range All(src) {
		if err != nil {
			return err
		}
		lw.written = 0

		if err := fn(lw, line); err == ErrDrop {
			continue
		} else if err != nil {
			return err
		}
		if lw.written > 0 {
			lw.linesWritten++
		}
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if _, err := src.Write(buf.Bytes()); err != nil {
		return err
	}
	return src.Truncate(int64(buf.Len()))
}

// InsertAt inserts l before the line at position n (1-based).
func InsertAt[T Text](src Truncator, l T, n int) error {
	if n < 1 {
		return errors.New("line number must be greater than 0")
	}
	lb := toBytes(l)
	return Rewrite(src, func(w io.Writer, line *Line) error {
		if line.Number == n {
			if _, err := w.Write(lb); err != nil {
				return err
			}
			if _, err := io.WriteString(w, EOL); err != nil {
				return err
			}
		}
		_, err := w.Write(line.Content)
		return err
	})
}

// Truncate keeps only the first n lines in src.
func Truncate(src Truncator, n int) error {
	if n < 1 {
		return errors.New("line number must be greater than 0")
	}
	return Rewrite(src, func(w io.Writer, line *Line) error {
		if line.Number > n {
			return nil
		}
		_, err := w.Write(line.Content)
		return err
	})
}

// ReplaceFunc replaces the first n lines matching fn with replacement.
// If n < 0, all matching lines are replaced.
func ReplaceFunc[T Text](f Truncator, fn func(line T) bool, replacement T, n int) error {
	if n == 0 {
		return nil
	}
	rb := toBytes(replacement)
	count := 0
	return Rewrite(f, func(w io.Writer, l *Line) error {
		if (n < 0 || count < n) && fn(fromBytes[T](l.Content)) {
			count++
			_, err := w.Write(rb)
			return err
		}
		_, err := w.Write(l.Content)
		return err
	})
}

// Replace replaces the first n lines equal to old with replacement.
// If n < 0, all matching lines are replaced.
func Replace[T Text](f Truncator, old, replacement T, n int) error {
	return ReplaceFunc(f, wrapFunc(old, equal[T]), replacement, n)
}

// RemoveFunc removes the first n lines matching fn.
// If n < 0, all matching lines are removed.
func RemoveFunc[T Text](f Truncator, fn func(line T) bool, n int) error {
	if n == 0 {
		return nil
	}
	count := 0
	return Rewrite(f, func(w io.Writer, l *Line) error {
		if (n < 0 || count < n) && fn(fromBytes[T](l.Content)) {
			count++
			return nil
		}
		_, err := w.Write(l.Content)
		return err
	})
}

// Remove removes the first n lines equal to str.
// If n < 0, all matching lines are removed.
func Remove[T Text](f Truncator, str T, n int) error {
	return RemoveFunc(f, wrapFunc(str, equal[T]), n)
}
