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
