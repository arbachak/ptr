# ptr

Generic pointer helpers with zero dependencies.

## Usage

`ptr.To(value)` returns a pointer to a copy of `value`.

```go
p := ptr.To(42) // *int
```

`ptr.From(p)` returns the value pointed to by `p`, or the zero value if `p` is nil.

```go
ptr.From(p) // 42

var n *int
ptr.From(n) // 0
```

In [Go 1.26 and later](https://go.dev/doc/go1.26#language), you can use `new(value)` instead of `ptr.To(value)`.

If you need a function value, use `f := ptr.To[int]`.
