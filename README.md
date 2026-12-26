# ptr

Generic pointer helpers with zero dependencies.

## Usage

`ptr.To(value)` returns a pointer to a copy of `value`.

In [Go 1.26 and later](https://go.dev/doc/go1.26#language), you can use `new(value)` instead of `ptr.To(value)`.

Use `ptr.To[int]` when you need a function value.

```go
p := ptr.To(42) // *int

f := ptr.To[int] // func(int) *int
f(7)             // *int
```

`ptr.From(p)` returns the value pointed to by `p`, or the zero value if `p` is nil.

```go
ptr.From(p) // 42

var n *int
ptr.From(n) // 0
```

`ptr.FromOr(p, def)` returns the value pointed to by `p`, or `def` if `p` is nil.

```go
ptr.FromOr(p, 100) // 42
ptr.FromOr(n, 100) // 100
```

`ptr.Equal(a, b)` reports whether both pointers are nil or point to equal values.

```go
ptr.Equal(p, ptr.To(42)) // true
ptr.Equal(n, ptr.To(0))  // false
```

`ptr.Clone(p)` returns a pointer to a shallow copy of `*p`, or nil if `p` is nil.

```go
q := ptr.Clone(p)
*q = 100 // *p is still 42

ptr.Clone(n) // nil
```
