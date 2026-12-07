//go:build go1.26

package ptr

// To returns a pointer to a shallow copy of v.
func To[T any](v T) *T {
	return new(v)
}
