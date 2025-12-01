package lines

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// memFile implements Truncator for benchmarking
type memFile struct {
	buf *bytes.Buffer
	pos int64
}

func (m *memFile) Read(p []byte) (n int, err error) {
	if m.pos >= int64(m.buf.Len()) {
		return 0, io.EOF
	}
	n = copy(p, m.buf.Bytes()[m.pos:])
	m.pos += int64(n)
	return n, nil
}

func (m *memFile) Write(p []byte) (n int, err error) {
	// For simplicity, we overwrite from current position
	data := m.buf.Bytes()
	if m.pos >= int64(len(data)) {
		m.buf.Write(p)
	} else {
		copy(data[m.pos:], p)
		if int(m.pos)+len(p) > len(data) {
			m.buf.Write(p[len(data)-int(m.pos):])
		}
	}
	m.pos += int64(len(p))
	return len(p), nil
}

func (m *memFile) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekStart:
		m.pos = offset
	case io.SeekCurrent:
		m.pos += offset
	case io.SeekEnd:
		m.pos = int64(m.buf.Len()) + offset
	}
	return m.pos, nil
}

func (m *memFile) Truncate(n int64) error {
	m.buf.Truncate(int(n))
	return nil
}

func generateTestData(lines, lineLength int) []byte {
	var buf bytes.Buffer
	line := strings.Repeat("x", lineLength)
	for i := 0; i < lines; i++ {
		if i > 0 {
			buf.WriteString("\n")
		}
		buf.WriteString(line)
	}
	return buf.Bytes()
}

func BenchmarkAll(b *testing.B) {
	data := generateTestData(1000, 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range All(r) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 1000 {
			b.Fatalf("expected 1000 lines, got %d", count)
		}
	}
}

func BenchmarkBackward(b *testing.B) {
	data := generateTestData(1000, 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range Backward(r) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 1000 {
			b.Fatalf("expected 1000 lines, got %d", count)
		}
	}
}

func BenchmarkHead(b *testing.B) {
	data := generateTestData(1000, 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range Head(r, 10) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 10 {
			b.Fatalf("expected 10 lines, got %d", count)
		}
	}
}

func BenchmarkTail(b *testing.B) {
	data := generateTestData(1000, 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range Tail(r, 10) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 10 {
			b.Fatalf("expected 10 lines, got %d", count)
		}
	}
}

func BenchmarkContains(b *testing.B) {
	data := generateTestData(1000, 80)
	searchLine := strings.Repeat("x", 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		found, err := Contains(All(r), searchLine)
		if err != nil {
			b.Fatal(err)
		}
		if !found {
			b.Fatal("expected to find line")
		}
	}
}

func BenchmarkFilter(b *testing.B) {
	data := generateTestData(1000, 80)
	searchLine := strings.Repeat("x", 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range Filter(All(r), searchLine) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 1000 {
			b.Fatalf("expected 1000 lines, got %d", count)
		}
	}
}

func BenchmarkRewrite(b *testing.B) {
	data := generateTestData(100, 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mf := &memFile{buf: bytes.NewBuffer(append([]byte(nil), data...))}
		err := Rewrite(mf, func(w io.Writer, line *Line) error {
			_, err := w.Write(line.Content)
			return err
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkReplace(b *testing.B) {
	data := generateTestData(100, 80)
	oldLine := strings.Repeat("x", 80)
	newLine := strings.Repeat("y", 80)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		mf := &memFile{buf: bytes.NewBuffer(append([]byte(nil), data...))}
		err := Replace(mf, oldLine, newLine, 1)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLargeFile(b *testing.B) {
	data := generateTestData(10000, 100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r := bytes.NewReader(data)
		count := 0
		for _, err := range All(r) {
			if err != nil {
				b.Fatal(err)
			}
			count++
		}
		if count != 10000 {
			b.Fatalf("expected 10000 lines, got %d", count)
		}
	}
}
