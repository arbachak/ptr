package ptr_test

import (
	"testing"

	"github.com/arbachak/ptr"
)

func TestClone(t *testing.T) {
	if got := ptr.Clone[int](nil); got != nil {
		t.Errorf("Clone[int](nil) = %v, want nil", got)
	}

	for _, want := range []int{42, 0} {
		v := want
		p := ptr.Clone(&v)
		v++
		checkValue(t, p, want)
	}

	src := []int{1}
	p := ptr.Clone(&src)

	src[0]++
	src = src[:0]

	if p == nil || len(*p) != 1 || (*p)[0] != 2 {
		t.Errorf("after shortening source to %v, clone = %v, want &[2]", src, p)
	}
}
