package lines_test

import (
	"bytes"
	"io"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"mz.attahri.com/code/lines"
)

func TestRewrite(t *testing.T) {
	// Line to drop (line 22, last line)
	const dropIdx = 21 // 0-based index
	const dropStr = "GSV0U2DXCV9VLI3D,2009-09-05,Joellen,Lam,kristyn-sellers-reinhart612@unnecessary.com"
	// Line to replace (line 5)
	const replaceIdx = 4 // 0-based index
	const replaceStr = "1TCH1LET6LN8P49H,1982-03-08,Karren,Vandyke,kathrin-givens872@rebates.com"
	replacement := time.Now().String()

	fn := func(w io.Writer, line *lines.Line) error {
		switch line.String() {
		case dropStr:
			return lines.ErrDrop
		case replaceStr:
			_, err := io.WriteString(w, replacement)
			return err
		default:
			_, err := w.Write(line.Content)
			return err
		}
	}

	src := newMemFile(fixtureRW)
	err := lines.Rewrite(src, fn)
	if err != nil {
		t.Fatal(err)
	}

	_, err = src.Seek(0, io.SeekStart)
	if err != nil {
		t.Fatal(err)
	}

	var og []string
	for line, err := range lines.All(bytes.NewReader(fixtureRW)) {
		if err != nil {
			t.Fatal(err)
		}
		og = append(og, line.String())
	}
	// Remove the dropped line
	og = append(og[:dropIdx], og[dropIdx+1:]...)
	// Replace the line (adjust index since we removed one after it)
	og[replaceIdx] = replacement

	var altered []string
	for line, err := range lines.All(bytes.NewReader(src.buf)) {
		if err != nil {
			t.Fatal(err)
		}
		altered = append(altered, line.String())
	}

	if len(og) != len(altered) {
		t.Fatal("line counts don't match", len(og), len(altered))
	}

	for i, line := range og {
		if altered[i] != line {
			t.Logf("line %d mismatch:\n  expected: %q\n  got: %q", i+1, line, altered[i])
			t.Fatal("lines don't match")
		}
	}
}

// Remove all comment lines starting with "#"
// from a file.
func ExampleRewrite() {
	fn := func(w io.Writer, line *lines.Line) error {
		if strings.HasPrefix(line.String(), "#") {
			return lines.ErrDrop
		}
		_, err := w.Write(line.Content)
		return err
	}

	f, err := os.OpenFile("file.txt", os.O_RDWR, 0o644)
	if err != nil {
		log.Fatal(err)
	}

	if err := lines.Rewrite(f, fn); err != nil {
		f.Close() //nolint:errcheck // best effort cleanup before exit
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

func TestReplace(t *testing.T) {
	const old = "1TCH1LET6LN8P49H,1982-03-08,Karren,Vandyke,kathrin-givens872@rebates.com"
	const replacement = "REPLACED_LINE"

	src := newMemFile(fixtureRW)
	err := lines.Replace(src, old, replacement, 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	found, err := lines.Contains(lines.All(src), replacement)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("replacement line not found")
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	foundOld, err := lines.Contains(lines.All(src), old)
	if err != nil {
		t.Fatal(err)
	}
	if foundOld {
		t.Fatal("original line should have been replaced")
	}
}

func TestReplaceMultiple(t *testing.T) {
	// Create a file with duplicate lines
	content := []byte("line1\ndup\nline3\ndup\nline5\ndup")
	src := newMemFile(content)

	err := lines.Replace(src, "dup", "REPLACED", 2)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	var result []string
	for line, err := range lines.All(src) {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, line.String())
	}

	// Count replacements
	replaced := 0
	originals := 0
	for _, l := range result {
		if l == "REPLACED" {
			replaced++
		}
		if l == "dup" {
			originals++
		}
	}

	if replaced != 2 {
		t.Fatalf("expected 2 replacements, got %d", replaced)
	}
	if originals != 1 {
		t.Fatalf("expected 1 original remaining, got %d", originals)
	}
}

func TestRemove(t *testing.T) {
	const toRemove = "1TCH1LET6LN8P49H,1982-03-08,Karren,Vandyke,kathrin-givens872@rebates.com"

	src := newMemFile(fixtureRW)

	// Get original count
	originalCount, err := lines.CountFunc(lines.All(src), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	err = lines.Remove(src, toRemove, 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	newCount, err := lines.CountFunc(lines.All(src), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	if newCount != originalCount-1 {
		t.Fatalf("expected %d lines, got %d", originalCount-1, newCount)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	found, err := lines.Contains(lines.All(src), toRemove)
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Fatal("line should have been removed")
	}
}

func TestRemoveNoLeadingNewlineAfterFirstLineDrop(t *testing.T) {
	src := newMemFile([]byte("first\nsecond\nthird"))

	if err := lines.Remove(src, "first", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	data, err := io.ReadAll(src)
	if err != nil {
		t.Fatal(err)
	}

	expected := "second\nthird"
	if string(data) != expected {
		t.Fatalf("expected %q, got %q", expected, string(data))
	}
}

func TestRemoveMultiple(t *testing.T) {
	content := []byte("keep\nremove\nkeep\nremove\nkeep\nremove")
	src := newMemFile(content)

	err := lines.Remove(src, "remove", 2)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	var result []string
	for line, err := range lines.All(src) {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, line.String())
	}

	removeCount := 0
	for _, l := range result {
		if l == "remove" {
			removeCount++
		}
	}

	if removeCount != 1 {
		t.Fatalf("expected 1 'remove' remaining, got %d", removeCount)
	}
	if len(result) != 4 {
		t.Fatalf("expected 4 lines, got %d", len(result))
	}
}

func TestTruncate(t *testing.T) {
	src := newMemFile(fixtureRW)

	err := lines.Truncate(src, 5)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	count, err := lines.CountFunc(lines.All(src), func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}

	if count != 5 {
		t.Fatalf("expected 5 lines after truncate, got %d", count)
	}
}

func TestInsertAt(t *testing.T) {
	content := []byte("line1\nline2\nline3")
	src := newMemFile(content)

	err := lines.InsertAt(src, "INSERTED", 2)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}

	var result []string
	for line, err := range lines.All(src) {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, line.String())
	}

	expected := []string{"line1", "INSERTED", "line2", "line3"}
	if len(result) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(result))
	}

	for i, l := range expected {
		if result[i] != l {
			t.Fatalf("line %d: expected %q, got %q", i+1, l, result[i])
		}
	}
}

func TestTransform(t *testing.T) {
	content := []byte("hello\nworld\nfoo")
	src := bytes.NewReader(content)
	var dst bytes.Buffer

	fn := func(w io.Writer, line *lines.Line) error {
		upper := strings.ToUpper(line.String())
		_, err := io.WriteString(w, upper)
		return err
	}

	err := lines.Transform(src, &dst, fn)
	if err != nil {
		t.Fatal(err)
	}

	var result []string
	for line, err := range lines.All(bytes.NewReader(dst.Bytes())) {
		if err != nil {
			t.Fatal(err)
		}
		result = append(result, line.String())
	}

	expected := []string{"HELLO", "WORLD", "FOO"}
	if len(result) != len(expected) {
		t.Fatalf("expected %d lines, got %d", len(expected), len(result))
	}

	for i, l := range expected {
		if result[i] != l {
			t.Fatalf("line %d: expected %q, got %q", i+1, l, result[i])
		}
	}
}
