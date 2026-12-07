package ptr_test

import (
	"testing"

	"github.com/arbachak/ptr"
)

func TestToValues(t *testing.T) {
	type point struct{ x, y int }
	p := point{x: 1, y: 2}

	checkValue(t, ptr.To(0), 0)
	checkValue[point](t, ptr.To(p), p)
	checkValue(t, ptr.To[*int](nil), (*int)(nil))
}

func TestToIndependentCopies(t *testing.T) {
	v := 42
	first, second := ptr.To(v), ptr.To(v)

	checkValue(t, first, v)
	checkValue(t, second, v)
	if first == second || first == &v || second == &v {
		t.Error("source and both copies must have distinct addresses")
	}
}

func TestToInterface(t *testing.T) {
	for _, want := range []any{42, nil, (*int)(nil)} {
		p := ptr.To[any](want)
		if p == nil || *p != want {
			t.Errorf("To[any](%#v) did not preserve the interface value", want)
		}
	}
}

func TestToShallowCopy(t *testing.T) {
	src := []int{1}
	p := ptr.To(src)

	src[0]++
	src = src[:0]

	if p == nil || len(*p) != 1 || (*p)[0] != 2 {
		t.Errorf("after shortening source to %v, copy = %v, want &[2]", src, p)
	}
}

func checkValue[T comparable](t *testing.T, got *T, want T) {
	t.Helper()
	if got == nil {
		t.Fatalf("got nil, want a pointer to %#v", want)
	}
	if *got != want {
		t.Errorf("pointed-to value = %#v, want %#v", *got, want)
	}
}
