package lines

import (
	"bytes"
	"errors"
	"io"
	"iter"
)

// Scanner iterates over lines, yielding each line and any error encountered.
type Scanner = iter.Seq2[*Line, error]

// EOL is the line separator used when splitting and joining lines.
const EOL string = "\n"

func newScanner(src io.Reader) Scanner {
	return func(yield func(*Line, error) bool) {
		s := &scanner{r: src}
		for {
			line, err := s.next()
			if err == io.EOF {
				return
			}
			if !yield(line, err) {
				return
			}
			if err != nil {
				return
			}
		}
	}
}

func newReverseScanner(src io.ReadSeeker) Scanner {
	return func(yield func(*Line, error) bool) {
		rs := &reverseScanner{r: src, cur: -1}
		for {
			line, err := rs.next()
			if err == io.EOF {
				return
			}
			if !yield(line, err) {
				return
			}
			if err != nil {
				return
			}
		}
	}
}

type scanner struct {
	r      io.Reader
	lineno int
	err    error
	buf    []byte
	tmp    []byte // reusable read buffer
}

func (s *scanner) next() (l *Line, err error) {
	if s.err != nil && s.err != io.EOF {
		return nil, s.err
	}

	if s.lineno == 0 || !bytes.Contains(s.buf, []byte(EOL)) {
		s.err = s.readBytes()
		if s.err != nil && s.err != io.EOF {
			return nil, s.err
		}
	}

	if s.err == io.EOF && len(s.buf) == 0 {
		return nil, io.EOF
	}

	var b []byte
	i := bytes.Index(s.buf, []byte(EOL))
	if i == -1 {
		b = s.buf
		s.buf = s.buf[:0]
		s.err = io.EOF
	} else {
		b = s.buf[:i]
		s.buf = s.buf[i+1:]
	}
	s.lineno++

	return &Line{
		Content: bytes.TrimRight(b, "\r\n"),
		Number:  s.lineno,
	}, nil
}

func (s *scanner) readBytes() (err error) {
	if s.tmp == nil {
		s.tmp = make([]byte, 4096)
	}
	for !bytes.Contains(s.buf, []byte(EOL)) {
		n, err := s.r.Read(s.tmp)
		s.buf = append(s.buf, s.tmp[:n]...)
		if err != nil {
			return err
		}
	}
	return nil
}

type reverseScanner struct {
	r      io.ReadSeeker
	err    error
	lineno int
	cur    int64
	buf    []byte
	tmp    []byte // reusable read buffer
}

func (rs *reverseScanner) next() (l *Line, err error) {
	if rs.err != nil && rs.err != io.EOF {
		return nil, rs.err
	}

	for !bytes.Contains(rs.buf, []byte(EOL)) && rs.err != io.EOF {
		rs.err = rs.readBytes()
		if rs.err != nil && rs.err != io.EOF {
			return nil, rs.err
		}
	}

	if rs.lineno == 0 {
		rs.trimTrailingEOL()
	}

	if rs.err == io.EOF && len(rs.buf) == 0 {
		return nil, io.EOF
	}

	var b []byte
	i := bytes.LastIndex(rs.buf, []byte(EOL))
	if i == -1 {
		b = rs.buf
		rs.buf = rs.buf[:0]
		rs.err = io.EOF
	} else {
		b = rs.buf[i+1:]
		rs.buf = rs.buf[:i]
	}
	rs.lineno++

	return &Line{
		Content: bytes.TrimRight(b, "\r\n"),
		Number:  rs.lineno,
	}, nil
}

func (rs *reverseScanner) readBytes() (err error) {
	if rs.cur == -1 {
		rs.cur, err = rs.r.Seek(0, io.SeekEnd)
		if err != nil {
			return err
		}
	}
	if rs.tmp == nil {
		rs.tmp = make([]byte, 1024)
	}
	for !bytes.Contains(rs.buf, []byte(EOL)) {
		if rs.cur == 0 {
			// No more data to read; let caller emit what's buffered.
			return io.EOF
		}
		readSize := int64(len(rs.tmp))
		pos := rs.cur - readSize
		if pos < 0 {
			readSize = rs.cur
			pos = 0
		}
		rs.cur, err = rs.r.Seek(pos, io.SeekStart)
		if err != nil {
			return err
		}

		n, err := rs.r.Read(rs.tmp[:readSize])
		newBuf := make([]byte, n+len(rs.buf))
		copy(newBuf, rs.tmp[:n])
		copy(newBuf[n:], rs.buf)
		rs.buf = newBuf
		if errors.Is(err, io.EOF) {
			err = nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (rs *reverseScanner) trimTrailingEOL() {
	if len(rs.buf) == 0 {
		return
	}
	trimmed := bytes.TrimRight(rs.buf, "\r\n")
	if len(trimmed) == 0 {
		return
	}

	// Remove exactly one trailing line ending (LF or CRLF).
	if rs.buf[len(rs.buf)-1] == '\n' {
		rs.buf = rs.buf[:len(rs.buf)-1]
		if len(rs.buf) > 0 && rs.buf[len(rs.buf)-1] == '\r' {
			rs.buf = rs.buf[:len(rs.buf)-1]
		}
	} else if rs.buf[len(rs.buf)-1] == '\r' {
		rs.buf = rs.buf[:len(rs.buf)-1]
	}
}
