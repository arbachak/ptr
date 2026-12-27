# ptr

[![Go Reference](https://pkg.go.dev/badge/github.com/arbachak/ptr.svg)](https://pkg.go.dev/github.com/arbachak/ptr)
[![CI](https://github.com/arbachak/ptr/actions/workflows/ci.yml/badge.svg)](https://github.com/arbachak/ptr/actions/workflows/ci.yml)

Generic pointer helpers for Go 1.18+ with zero dependencies.

## Installation

```sh
go get github.com/arbachak/ptr
```

## Usage

```go
import "github.com/arbachak/ptr"
```

For optional fields, `ptr.FromOr` uses the default only when the pointer is `nil`.

```go
var retries *int
ptr.FromOr(retries, 3) // 3

retries = ptr.To(0)
ptr.FromOr(retries, 3) // 0
```

In [Go 1.26 and later](https://go.dev/doc/go1.26#language), you can use `new(value)` instead of `ptr.To(value)`. Use `ptr.To[int]` when you need a function value.

```go
p := ptr.To(42) // *int
var n *int

f := ptr.To[int] // func(int) *int
f(7)             // *int

ptr.From(p) // 42
ptr.From(n) // 0

ptr.Equal(p, ptr.To(42)) // true
ptr.Equal(n, ptr.To(0))  // false

sameLen := func(a, b []int) bool { return len(a) == len(b) }
ptr.EqualFunc(ptr.To([]int{1}), ptr.To([]int{2}), sameLen) // true

q := ptr.Clone(p) // shallow copy
*q = 100          // *p is still 42
ptr.Clone(n)      // nil

isZero := func(v int) bool { return v == 0 }
ptr.Map(p, isZero) // pointer to false
ptr.Map(n, isZero) // nil
```
