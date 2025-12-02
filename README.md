[![GoDoc reference](https://img.shields.io/badge/godoc-reference-blue.svg)](https://pkg.go.dev/mz.attahri.com/code/lines)
[![Lint](https://github.com/mzattahri/backoff/actions/workflows/lint.yml/badge.svg)](https://github.com/mzattahri/lines/actions/workflows/lint.yml)
[![Test](https://github.com/mzattahri/backoff/actions/workflows/test.yml/badge.svg)](https://github.com/mzattahri/lines/actions/workflows/test.yml)

# Lines

Package `lines` provides iterator-based tools to read, search, and modify lines in text files and streams.

```shell
go get mz.attahri.com/code/lines
```

## Example

```go
// Count TODO comments in a file
count, err := lines.CountFunc(lines.All(r), func(line string) bool {
    return strings.Contains(line, "TODO")
})
```

See [godoc](https://pkg.go.dev/mz.attahri.com/code/lines) for complete documentation and examples.

## Contributions

Contributions are welcome via Pull Requests.
