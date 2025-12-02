# Changelog

## v0.2.1

- Improved examples and documentation.

## v0.2.0

### Added

- `Skip(s Scanner, n int) Scanner` - skip first n lines
- `TakeWhile[T Text](s Scanner, fn func(T) bool) Scanner` - yield lines while predicate holds
- `SkipWhile[T Text](s Scanner, fn func(T) bool) Scanner` - skip lines while predicate holds
- `Map[T Text](s Scanner, fn func(*Line) T) iter.Seq2[T, error]` - transform lines
- `Collect(s Scanner) ([]*Line, error)` - materialize iterator into slice
- `Range(s Scanner, start, end int) Scanner` - lines between start and end (inclusive)
- `LastIndex[T Text](s Scanner, l T) (int, error)` - find last occurrence
- `LastIndexFunc[T Text](s Scanner, fn func(T) bool) (int, error)` - find last match
- `FindAll[T Text](s Scanner, fn func(T) bool) ([]int, error)` - find all matching line numbers
- `Line.Reset()` - reset read cursor for io.Reader interface
- `Line.Len()` - return line length in bytes

### Changed

- `Line.Bytes()` now returns a copy instead of aliasing internal storage
- `Transform` now handles `ErrDrop` consistently with `Rewrite`

## v0.1.0

Initial release.
