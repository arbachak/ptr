package ptr_test

import (
	"testing"

	"github.com/arbachak/ptr"
)

func TestFrom(t *testing.T) {
	s := []int{1}
	if got := ptr.From(&s); len(got) != 1 || got[0] != 1 {
		t.Errorf("From(&s) = %v, want %v", got, s)
	}

	empty := []int{}
	if got := ptr.From(&empty); got == nil || len(got) != 0 {
		t.Errorf("From(&empty) = %#v, want []int{}", got)
	}

	if got := ptr.From[[]int](nil); got != nil {
		t.Errorf("From[[]int](nil) = %v, want nil", got)
	}
}

func TestFromOr(t *testing.T) {
	for _, want := range []int{42, 0} {
		v := want
		if got := ptr.FromOr(&v, 8080); got != want {
			t.Errorf("FromOr(&v, 8080) = %d, want %d", got, want)
		}
	}

	if got := ptr.FromOr(nil, 8080); got != 8080 {
		t.Errorf("FromOr(nil, 8080) = %d, want 8080", got)
	}
}
