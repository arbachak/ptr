# ptr

Generic pointer helper with zero dependencies.

## Usage

`ptr.To(value)` returns a pointer to a copy of `value`.

```go
p := ptr.To(42)
```

In [Go 1.26 and later](https://go.dev/doc/go1.26#language), you can use `new(value)` directly.

If you need a function value, use `f := ptr.To[int]`.
