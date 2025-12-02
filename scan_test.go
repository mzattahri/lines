package lines_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"mz.attahri.com/code/lines"
)

// ExampleAll demonstrates iterating over all lines from a reader.
func ExampleAll() {
	const txt = "First line\nSecond line\nThird line"

	for line, err := range lines.All(strings.NewReader(txt)) {
		if err != nil {
			break
		}
		fmt.Printf("%d: %s\n", line.Number, line.Content)
	}
	// Output:
	// 1: First line
	// 2: Second line
	// 3: Third line
}

// ExampleBackward demonstrates iterating over lines in reverse order.
func ExampleBackward() {
	const txt = "First line\nSecond line\nThird line"

	for line, err := range lines.Backward(strings.NewReader(txt)) {
		if err != nil {
			break
		}
		fmt.Printf("%d: %s\n", line.Number, line.Content)
	}
	// Output:
	// 1: Third line
	// 2: Second line
	// 3: First line
}

// Testing strategy: compare SHA256 checksum of lines
// with checksum of original file.
func TestAll(t *testing.T) {
	src := bytes.NewReader(fixtureRO)

	h := sha256.New()
	if _, err := io.Copy(h, src); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	sum1 := h.Sum(nil)
	h.Reset()

	lineCount := 0
	for line, err := range lines.All(src) {
		if err != nil {
			t.Fatal(err)
		}
		content := line.Content
		if line.Number > 1 {
			content = append([]byte(lines.EOL), content...)
		}
		if _, err := h.Write(content); err != nil {
			t.Fatal(err)
		}
		lineCount++
	}

	sum2 := h.Sum(nil)
	if !bytes.Equal(sum1, sum2) {
		t.Fatal("checksum mismatch")
	}
	if lineCount == 0 {
		t.Fatal("no lines read")
	}
}

func TestBackward(t *testing.T) {
	f, err := os.Open("./test/file.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	// Collect lines in reverse
	var reverse []string
	for line, err := range lines.Backward(f) {
		if err != nil {
			t.Fatal(err)
		}
		reverse = append(reverse, line.String())
	}

	// Reset and get forward lines
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	var forward []string
	for line, err := range lines.All(f) {
		if err != nil {
			t.Fatal(err)
		}
		forward = append(forward, line.String())
	}

	if len(forward) != len(reverse) {
		t.Fatalf("count mismatch: forward=%d, reverse=%d", len(forward), len(reverse))
	}

	for i, line := range forward {
		if line != reverse[len(reverse)-1-i] {
			t.Fatalf("line %d doesn't match", i)
		}
	}
}

func TestBackwardSkipsTrailingDelimiter(t *testing.T) {
	data := []byte("line1\nline2\n")
	r := bytes.NewReader(data)

	var reverse []string
	for line, err := range lines.Backward(r) {
		if err != nil {
			t.Fatal(err)
		}
		reverse = append(reverse, line.String())
	}

	expected := []string{"line2", "line1"}
	if len(reverse) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(reverse))
	}
	for i, exp := range expected {
		if reverse[i] != exp {
			t.Fatalf("line %d: expected %q, got %q", i+1, exp, reverse[i])
		}
	}
}

func TestBackwardPreservesLeadingCarriageReturn(t *testing.T) {
	data := []byte("\rstart\nline2")
	r := bytes.NewReader(data)

	var reverse []string
	for line, err := range lines.Backward(r) {
		if err != nil {
			t.Fatal(err)
		}
		reverse = append(reverse, line.String())
	}

	expected := []string{"line2", "\rstart"}
	if len(reverse) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(reverse))
	}
	for i, exp := range expected {
		if reverse[i] != exp {
			t.Fatalf("line %d: expected %q, got %q", i+1, exp, reverse[i])
		}
	}
}

func TestFilter(t *testing.T) {
	content := "apple\nbanana\napple\ncherry\napple"
	r := strings.NewReader(content)

	var results []string
	for line, err := range lines.Filter[string](lines.All(r), "apple") {
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, line.String())
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	for _, s := range results {
		if s != "apple" {
			t.Fatalf("expected 'apple', got %q", s)
		}
	}
}

func TestFilterFunc(t *testing.T) {
	content := "apple\nbanana\napricot\ncherry\navocado"
	r := strings.NewReader(content)

	var results []string
	for line, err := range lines.FilterFunc[string](lines.All(r), func(s string) bool {
		return strings.HasPrefix(s, "a")
	}) {
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, line.String())
	}

	expected := []string{"apple", "apricot", "avocado"}
	if len(results) != len(expected) {
		t.Fatalf("expected %d results, got %d", len(expected), len(results))
	}
	for i, s := range expected {
		if results[i] != s {
			t.Fatalf("result %d: expected %q, got %q", i, s, results[i])
		}
	}
}

func TestTake(t *testing.T) {
	content := "line1\nline2\nline3\nline4\nline5"
	r := strings.NewReader(content)

	var results []string
	for line, err := range lines.Take(lines.All(r), 3) {
		if err != nil {
			t.Fatal(err)
		}
		results = append(results, line.String())
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	if results[0] != "line1" || results[2] != "line3" {
		t.Fatalf("unexpected results: %v", results)
	}
}
