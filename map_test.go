package ptr_test

import (
	"strconv"
	"testing"

	"github.com/arbachak/ptr"
)

func TestMap(t *testing.T) {
	calls := 0
	f := func(v int) string {
		calls++
		return strconv.Itoa(v)
	}

	if got := ptr.Map(nil, f); got != nil || calls != 0 {
		t.Errorf("Map(nil, f) = %v with %d calls, want nil with 0 calls", got, calls)
	}

	for _, v := range []int{42, 0} {
		calls = 0
		checkValue(t, ptr.Map(&v, f), strconv.Itoa(v))
		if calls != 1 {
			t.Errorf("f(%d) called %d times, want 1", v, calls)
		}
	}
}
