// Package lines provides iterator-based tools to read, search, and modify
// lines in text files and streams.
//
// # Line Numbers
//
// All line numbers in this package are 1-based to match editor conventions.
// The first line of a file is line 1, not line 0.
//
// # Iterators
//
// The core abstraction is [Scanner], a type alias for iter.Seq2[*Line, error].
// Create scanners with [All] (forward) or [Backward] (reverse), then compose
// them with [Filter], [Take], [Head], and [Tail].
//
// # Searching
//
// Use [Contains], [ContainsFunc], [Index], and [Count] to search through lines.
// These functions accept a [Scanner], allowing them to work with any iterator.
//
// # Modifying
//
// Use [Rewrite] for in-place file transformations, or convenience functions
// like [Replace], [Remove], [InsertAt], and [Truncate]. Note that [Rewrite]
// buffers the entire file in memory; for large files, use [Transform] with
// a temporary file instead.
package lines

import (
	"bytes"
	"io"
)

// Text is a constraint for types that can represent line content.
type Text interface {
	~string | ~[]byte
}

// Line represents a single line from a source.
// It implements [io.Reader], [io.ReaderAt], and [io.WriterTo].
type Line struct {
	cur     int    // read cursor for io.Reader
	Content []byte // line content without the trailing newline
	Number  int    // 1-based line number
}

// Equal reports whether l and o have the same content and number.
func (l *Line) Equal(o *Line) bool {
	return bytes.Equal(l.Content, o.Content) && l.Number == o.Number
}

// Read implements [io.Reader].
func (l *Line) Read(p []byte) (n int, err error) {
	if l.cur >= len(l.Content) {
		return 0, io.EOF
	}
	n = copy(p, l.Content[l.cur:])
	l.cur += n
	return
}

// ReadAt implements [io.ReaderAt].
func (l *Line) ReadAt(p []byte, off int64) (n int, err error) {
	if off >= int64(len(l.Content)) {
		return 0, io.EOF
	}
	n = copy(p, l.Content[off:])
	if n < len(p) {
		err = io.EOF
	}
	return
}

// WriteTo implements [io.WriterTo].
func (l *Line) WriteTo(w io.Writer) (int64, error) {
	n, err := w.Write(l.Content)
	return int64(n), err
}

// String returns the line content as a string.
func (l *Line) String() string {
	return string(l.Content)
}

// Bytes returns the line content as a byte slice.
func (l *Line) Bytes() []byte {
	return l.Content
}

// toBytes converts a Text value to []byte.
func toBytes[T Text](v T) []byte {
	switch v := any(v).(type) {
	case string:
		return []byte(v)
	case []byte:
		return v
	}
	panic("unreachable")
}

// fromBytes converts []byte to a Text value.
func fromBytes[T Text](b []byte) T {
	var zero T
	switch any(zero).(type) {
	case string:
		v, ok := any(string(b)).(T)
		if !ok {
			panic("unexpected type")
		}
		return v
	case []byte:
		v, ok := any(b).(T)
		if !ok {
			panic("unexpected type")
		}
		return v
	}
	panic("unreachable")
}

func equal[T Text](a, b T) bool {
	return bytes.Equal(toBytes(a), toBytes(b))
}

func wrapFunc[T Text](arg T, fn func(a, b T) bool) func(l T) bool {
	return func(l T) bool {
		return fn(l, arg)
	}
}

// All returns an iterator over all lines in r, starting from the beginning.
func All(r io.Reader) Scanner {
	return newScanner(r)
}

// Backward returns an iterator over all lines in r, starting from the end.
// The returned lines are in reverse order (last line first).
// Line numbers are assigned sequentially starting from 1, so the last line
// of the file has Number 1, the second-to-last has Number 2, and so on.
func Backward(r io.ReadSeeker) Scanner {
	return newReverseScanner(r)
}

// Head returns an iterator over the first n lines in r.
// Returns an empty iterator if n <= 0.
func Head(r io.Reader, n int) Scanner {
	return Take(All(r), n)
}

// Tail returns an iterator over the last n lines in r.
// Lines are returned in reverse order (last line first).
// Returns an empty iterator if n <= 0.
func Tail(r io.ReadSeeker, n int) Scanner {
	return Take(Backward(r), n)
}

// Filter returns an iterator that yields only lines equal to l.
func Filter[T Text](s Scanner, l T) Scanner {
	lb := toBytes(l)
	return FilterFunc[T](s, func(line T) bool {
		return bytes.Equal(toBytes(line), lb)
	})
}

// FilterFunc returns an iterator that yields only lines for which fn returns true.
func FilterFunc[T Text](s Scanner, fn func(T) bool) Scanner {
	return func(yield func(*Line, error) bool) {
		for line, err := range s {
			if err != nil {
				yield(nil, err)
				return
			}
			if fn(fromBytes[T](line.Content)) {
				if !yield(line, nil) {
					return
				}
			}
		}
	}
}

// Take returns an iterator limited to the first n lines from s.
// Returns an empty iterator if n <= 0.
func Take(s Scanner, n int) Scanner {
	return func(yield func(*Line, error) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for line, err := range s {
			if !yield(line, err) || err != nil {
				return
			}
			count++
			if count >= n {
				return
			}
		}
	}
}

// Index returns the 1-based line number of the first line equal to l.
// Returns 0 if not found.
func Index[T Text](s Scanner, l T) (lineno int, err error) {
	_, lineno, err = ContainsFunc(s, wrapFunc(l, equal[T]))
	return
}

// Get returns the line at position n (1-based).
// Returns nil if n is out of range.
func Get(s Scanner, n int) (*Line, error) {
	if n == 0 {
		return nil, nil
	}
	for line, err := range s {
		if err != nil {
			return nil, err
		}
		if line.Number == n {
			return line, nil
		}
	}
	return nil, nil
}

// Contains reports whether s contains a line equal to l.
func Contains[T Text](s Scanner, l T) (bool, error) {
	lb := toBytes(l)
	for line, err := range s {
		if err != nil {
			return false, err
		}
		if bytes.Equal(line.Content, lb) {
			return true, nil
		}
	}
	return false, nil
}

// ContainsFunc returns the content and 1-based line number of the first line
// for which fn returns true. Returns zero values if not found.
func ContainsFunc[T Text](s Scanner, fn func(l T) bool) (content T, lineno int, err error) {
	for line, err := range s {
		if err != nil {
			return content, 0, err
		}
		v := fromBytes[T](line.Content)
		if fn(v) {
			return v, line.Number, nil
		}
	}
	return content, 0, nil
}

// Count returns the number of lines equal to l.
func Count[T Text](s Scanner, l T) (int, error) {
	return CountFunc(s, wrapFunc(l, equal[T]))
}

// CountFunc returns the number of lines for which fn returns true.
func CountFunc[T Text](s Scanner, fn func(T) bool) (int, error) {
	count := 0
	for line, err := range s {
		if err != nil {
			return count, err
		}
		if fn(fromBytes[T](line.Content)) {
			count++
		}
	}
	return count, nil
}
