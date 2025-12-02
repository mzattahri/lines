package lines_test

import (
	"fmt"
	"strings"

	"mz.attahri.com/code/lines"
)

// ExampleHead demonstrates iterating over the first n lines of a reader.
func ExampleHead() {
	r := strings.NewReader("one\ntwo\nthree\nfour\nfive")
	for line, err := range lines.Head(r, 3) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// one
	// two
	// three
}

// ExampleTail demonstrates iterating over the last n lines of a reader in reverse order.
func ExampleTail() {
	r := strings.NewReader("one\ntwo\nthree\nfour\nfive")
	for line, err := range lines.Tail(r, 2) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// five
	// four
}

// ExampleFilter demonstrates filtering lines that exactly match a given value.
func ExampleFilter() {
	r := strings.NewReader("apple\nbanana\napricot\ncherry")
	for line, err := range lines.Filter(lines.All(r), "banana") {
		if err != nil {
			break
		}
		fmt.Printf("Line %d: %s\n", line.Number, line.String())
	}
	// Output:
	// Line 2: banana
}

// ExampleFilterFunc demonstrates filtering lines using a custom predicate function.
func ExampleFilterFunc() {
	r := strings.NewReader("apple\nbanana\napricot\ncherry")
	for line, err := range lines.FilterFunc[string](lines.All(r), func(s string) bool {
		return strings.HasPrefix(s, "a")
	}) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// apple
	// apricot
}

// ExampleTake demonstrates limiting a scanner to the first n lines.
func ExampleTake() {
	r := strings.NewReader("one\ntwo\nthree\nfour\nfive")
	for line, err := range lines.Take(lines.All(r), 2) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// one
	// two
}

// ExampleSkip demonstrates skipping the first n lines of a scanner.
func ExampleSkip() {
	r := strings.NewReader("one\ntwo\nthree\nfour\nfive")
	for line, err := range lines.Skip(lines.All(r), 3) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// four
	// five
}

// ExampleRange demonstrates extracting a range of lines by line number.
func ExampleRange() {
	r := strings.NewReader("one\ntwo\nthree\nfour\nfive")
	for line, err := range lines.Range(lines.All(r), 2, 4) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// two
	// three
	// four
}

// ExampleTakeWhile demonstrates yielding lines while a predicate holds true.
func ExampleTakeWhile() {
	r := strings.NewReader("# comment 1\n# comment 2\ncode\n# not a header")
	for line, err := range lines.TakeWhile[string](lines.All(r), func(s string) bool {
		return strings.HasPrefix(s, "#")
	}) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// # comment 1
	// # comment 2
}

// ExampleSkipWhile demonstrates skipping lines while a predicate holds true.
func ExampleSkipWhile() {
	r := strings.NewReader("# comment 1\n# comment 2\ncode\nmore code")
	for line, err := range lines.SkipWhile[string](lines.All(r), func(s string) bool {
		return strings.HasPrefix(s, "#")
	}) {
		if err != nil {
			break
		}
		fmt.Println(line.String())
	}
	// Output:
	// code
	// more code
}

// ExampleMap demonstrates transforming each line's content.
func ExampleMap() {
	r := strings.NewReader("hello\nworld")
	for upper, err := range lines.Map[string](lines.All(r), func(l *lines.Line) string {
		return strings.ToUpper(l.String())
	}) {
		if err != nil {
			break
		}
		fmt.Println(upper)
	}
	// Output:
	// HELLO
	// WORLD
}

// ExampleCollect demonstrates materializing a scanner into a slice.
func ExampleCollect() {
	r := strings.NewReader("one\ntwo\nthree")
	all, err := lines.Collect(lines.All(r))
	if err != nil {
		return
	}
	fmt.Printf("Got %d lines\n", len(all))
	fmt.Println(all[1].String())
	// Output:
	// Got 3 lines
	// two
}

// ExampleGet demonstrates retrieving a specific line by number.
func ExampleGet() {
	r := strings.NewReader("one\ntwo\nthree")
	line, err := lines.Get(lines.All(r), 2)
	if err != nil {
		return
	}
	fmt.Println(line.String())
	// Output:
	// two
}

// ExampleContains demonstrates checking if a line exists in a scanner.
func ExampleContains() {
	r := strings.NewReader("apple\nbanana\ncherry")
	found, err := lines.Contains(lines.All(r), "banana")
	if err != nil {
		return
	}
	fmt.Println(found)
	// Output:
	// true
}

// ExampleIndex demonstrates finding the line number of the first matching line.
func ExampleIndex() {
	r := strings.NewReader("apple\nbanana\ncherry")
	lineno, err := lines.Index(lines.All(r), "banana")
	if err != nil {
		return
	}
	fmt.Println(lineno)
	// Output:
	// 2
}

// ExampleLastIndex demonstrates finding the line number of the last matching line.
func ExampleLastIndex() {
	r := strings.NewReader("apple\nbanana\napple\ncherry")
	lineno, err := lines.LastIndex(lines.All(r), "apple")
	if err != nil {
		return
	}
	fmt.Println(lineno)
	// Output:
	// 3
}

// ExampleFindAll demonstrates finding all line numbers matching a predicate.
func ExampleFindAll() {
	r := strings.NewReader("TODO: first\ndone\nTODO: second\ndone")
	matches, err := lines.FindAll[string](lines.All(r), func(s string) bool {
		return strings.HasPrefix(s, "TODO")
	})
	if err != nil {
		return
	}
	fmt.Println(matches)
	// Output:
	// [1 3]
}

// ExampleCount demonstrates counting lines equal to a given value.
func ExampleCount() {
	r := strings.NewReader("apple\nbanana\napple\ncherry")
	n, err := lines.Count(lines.All(r), "apple")
	if err != nil {
		return
	}
	fmt.Println(n)
	// Output:
	// 2
}

// ExampleCountFunc demonstrates counting lines matching a predicate.
func ExampleCountFunc() {
	r := strings.NewReader("short\na]very long line here\nmedium")
	n, err := lines.CountFunc(lines.All(r), func(s string) bool {
		return len(s) > 10
	})
	if err != nil {
		return
	}
	fmt.Println(n)
	// Output:
	// 1
}
