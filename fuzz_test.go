package lines_test

import (
	"bytes"
	"io"
	"testing"

	"mz.attahri.com/code/lines"
)

func FuzzAll(f *testing.F) {
	f.Add([]byte("line1\nline2\nline3"))
	f.Add([]byte("single line"))
	f.Add([]byte(""))
	f.Add([]byte("\n"))
	f.Add([]byte("\n\n\n"))
	f.Add([]byte("no newline at end"))
	f.Add([]byte("line1\r\nline2\r\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		count := 0
		for line, err := range lines.All(bytes.NewReader(data)) {
			if err != nil {
				return
			}
			count++
			if line.Number != count {
				t.Errorf("line number mismatch: got %d, want %d", line.Number, count)
			}
		}
	})
}

func FuzzBackward(f *testing.F) {
	f.Add([]byte("line1\nline2\nline3"))
	f.Add([]byte("single line"))
	f.Add([]byte(""))
	f.Add([]byte("\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		for _, err := range lines.Backward(bytes.NewReader(data)) {
			if err != nil {
				return
			}
		}
	})
}

func FuzzHeadTail(f *testing.F) {
	f.Add([]byte("line1\nline2\nline3"), 2)
	f.Add([]byte("single"), 1)
	f.Add([]byte(""), 0)
	f.Add([]byte("a\nb\nc\nd\ne"), 10)

	f.Fuzz(func(t *testing.T, data []byte, n int) {
		var headCount int
		for _, err := range lines.Head(bytes.NewReader(data), n) {
			if err != nil {
				return
			}
			headCount++
		}
		if n > 0 && headCount > n {
			t.Errorf("Head returned more than %d lines: %d", n, headCount)
		}

		var tailCount int
		for _, err := range lines.Tail(bytes.NewReader(data), n) {
			if err != nil {
				return
			}
			tailCount++
		}
		if n > 0 && tailCount > n {
			t.Errorf("Tail returned more than %d lines: %d", n, tailCount)
		}
	})
}

func FuzzContains(f *testing.F) {
	f.Add([]byte("line1\nline2\nline3"), "line2")
	f.Add([]byte("hello world"), "hello world")
	f.Add([]byte(""), "anything")

	f.Fuzz(func(t *testing.T, data []byte, search string) {
		found, err := lines.Contains(lines.All(bytes.NewReader(data)), search)
		if err != nil {
			return
		}
		if found {
			idx, err := lines.Index(lines.All(bytes.NewReader(data)), search)
			if err != nil {
				return
			}
			if idx == 0 {
				t.Error("Contains returned true but Index returned 0")
			}
		}
	})
}

func FuzzRewrite(f *testing.F) {
	f.Add([]byte("line1\nline2\nline3"), "line2", "REPLACED")
	f.Add([]byte("a\nb\nc"), "b", "B")

	f.Fuzz(func(t *testing.T, data []byte, old, new string) {
		if len(data) == 0 || old == "" {
			return
		}

		src := newMemFile(data)
		err := lines.Replace(src, old, new, 1)
		if err != nil {
			return
		}

		if _, err := src.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}

		// Verify file is still readable
		for _, err := range lines.All(src) {
			if err != nil {
				t.Errorf("file unreadable after Replace: %v", err)
				return
			}
		}
	})
}

func FuzzLineRead(f *testing.F) {
	f.Add([]byte("hello world"), 5)
	f.Add([]byte("short"), 100)
	f.Add([]byte(""), 1)

	f.Fuzz(func(t *testing.T, content []byte, bufSize int) {
		if bufSize <= 0 || bufSize > 10000 {
			return
		}

		line := &lines.Line{Content: content, Number: 1}
		buf := make([]byte, bufSize)
		var total int

		for {
			n, err := line.Read(buf)
			total += n
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		}

		if total != len(content) {
			t.Errorf("Read total mismatch: got %d, want %d", total, len(content))
		}
	})
}
