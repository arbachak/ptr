package ptr

// Map returns a pointer to f(*p), or nil if p is nil.
func Map[T, U any](p *T, f func(T) U) *U {
	if p == nil {
		return nil
	}
	return To(f(*p))
}
