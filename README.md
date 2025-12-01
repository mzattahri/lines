[![GoDoc reference](https://img.shields.io/badge/godoc-reference-blue.svg)](https://pkg.go.dev/mz.attahri.com/code/lines)
[![Lint](https://github.com/mzattahri/backoff/actions/workflows/lint.yml/badge.svg)](https://github.com/mzattahri/lines/actions/workflows/lint.yml)
[![Test](https://github.com/mzattahri/backoff/actions/workflows/test.yml/badge.svg)](https://github.com/mzattahri/lines/actions/workflows/test.yml)

# Lines

Package `lines` provides iterator-based tools to read, search, and modify lines in text files and streams.

```shell
go get mz.attahri.com/code/lines
```

## Usage

### Scanning Lines

Iterate over lines from top to bottom using the iterator pattern:

```go
for line, err := range lines.All(file) {
    if err != nil {
        break
    }
    fmt.Printf("%d: %s\n", line.Number, line.Content)
}
```

Or from bottom to top with `Backward`:

```go
for line, err := range lines.Backward(file) {
    if err != nil {
        break
    }
    fmt.Println(line.String())
}
```

> **Note:** `Backward` returns lines in reverse order. Line numbers are assigned
> sequentially starting from 1, so the last line of the file has `Number: 1`,
> the second-to-last has `Number: 2`, and so on.

### Reading Lines

Use `Head` and `Tail` to limit iteration:

```go
// Iterate over first 10 lines
for line, err := range lines.Head(file, 10) {
    fmt.Println(line.String())
}

// Iterate over last 10 lines (in reverse order)
for line, err := range lines.Tail(file, 10) {
    fmt.Println(line.String())
}

// Get a specific line by number (1-based)
line, err := lines.Get(lines.All(file), 5)
```

### Composing Iterators

Iterators can be composed using `Filter`, `FilterFunc`, and `Take`:

```go
// Find all lines containing "error" (case-sensitive)
for line, err := range lines.Filter(lines.All(file), "error") {
    fmt.Printf("Line %d: %s\n", line.Number, line.String())
}

// Custom filtering with a function
for line, err := range lines.FilterFunc[string](lines.All(file), func(s string) bool {
    return strings.HasPrefix(s, "ERROR:")
}) {
    fmt.Println(line.String())
}

// Limit results
first5Errors := lines.Take(lines.Filter(lines.All(file), "error"), 5)
```

### Searching

```go
// Check if a line exists
found, err := lines.Contains(lines.All(file), "hello world")

// Find line number of first occurrence (returns 0 if not found)
lineno, err := lines.Index(lines.All(file), "hello world")

// Find with custom matching function
content, lineno, err := lines.ContainsFunc(lines.All(file), func(line string) bool {
    return strings.HasPrefix(line, "ERROR:")
})

// Count occurrences
count, err := lines.Count(lines.All(file), "TODO")

// Count with custom function
count, err := lines.CountFunc(lines.All(file), func(line string) bool {
    return len(line) > 80
})
```

### Modifying Files

All modification functions work on a `Truncator` interface, which `*os.File` satisfies:

```go
file, _ := os.OpenFile("data.txt", os.O_RDWR, 0644)
defer file.Close()

// Replace first 2 occurrences of a line
err := lines.Replace(file, "old line", "new line", 2)

// Replace all occurrences (n < 0)
err := lines.Replace(file, "old", "new", -1)

// Remove lines matching a condition
err := lines.RemoveFunc(file, func(line string) bool {
    return strings.HasPrefix(line, "#") // remove comments
}, -1)

// Insert a line before line 5
err := lines.InsertAt(file, "inserted line", 5)

// Keep only first 100 lines
err := lines.Truncate(file, 100)
```

### Rewriting Files

For complex transformations, use `Rewrite`:

```go
err := lines.Rewrite(file, func(w io.Writer, line *lines.Line) error {
    switch {
    case strings.HasPrefix(line.String(), "#"):
        return lines.ErrDrop // remove line
    case line.Number <= 3:
        _, err := w.Write(line.Content) // keep unchanged
        return err
    default:
        _, err := fmt.Fprintf(w, "LINE %d: %s", line.Number, line.Content)
        return err
    }
})
```

Use `Transform` to write to a different destination:

```go
var out bytes.Buffer
err := lines.Transform(src, &out, func(w io.Writer, line *lines.Line) error {
    upper := strings.ToUpper(line.String())
    _, err := io.WriteString(w, upper)
    return err
})
```

## Line Numbers

All line numbers in this package are **1-based** to match editor conventions.

- `All`: Line numbers start at 1 for the first line of the file
- `Backward`: Line numbers start at 1 for the *last* line of the file (reverse order)
- `Head`/`Tail`: Preserve the line numbering from their underlying iterator

## Memory Considerations

- **`Rewrite`**: Buffers the entire transformed file in memory before writing back.
  This ensures atomicity (original file is untouched if transformation fails) but
  uses O(file size) memory. Suitable for most configuration files and logs.

- **`Transform`**: Streams lines without buffering the entire file. For large files,
  use `Transform` with a temporary file:

```go
tmp, _ := os.CreateTemp("", "transform-*")
defer os.Remove(tmp.Name())

lines.Transform(src, tmp, fn)
tmp.Close()
os.Rename(tmp.Name(), "original.txt")
```

## Contributions

Contributions are welcome via Pull Requests.
