package ptr_test

import (
	"bytes"
	"testing"

	"github.com/arbachak/ptr"
)

func TestEqual(t *testing.T) {
	if !ptr.Equal[int](nil, nil) {
		t.Error("Equal(nil, nil) = false, want true")
	}
	if !ptr.Equal(ptr.To(42), ptr.To(42)) {
		t.Error("Equal(To(42), To(42)) = false, want true")
	}
	if ptr.Equal(ptr.To(42), ptr.To(7)) {
		t.Error("Equal(To(42), To(7)) = true, want false")
	}
	if ptr.Equal(nil, ptr.To(0)) {
		t.Error("Equal(nil, To(0)) = true, want false")
	}
	if ptr.Equal(ptr.To(0), nil) {
		t.Error("Equal(To(0), nil) = true, want false")
	}
}

func TestEqualFunc(t *testing.T) {
	check := func(a, b *[]byte, want bool, wantCalls int) {
		t.Helper()
		calls := 0
		got := ptr.EqualFunc(a, b, func(x, y []byte) bool {
			calls++
			return bytes.Equal(x, y)
		})
		if got != want || calls != wantCalls {
			t.Errorf("EqualFunc = %t with %d calls, want %t with %d calls", got, calls, want, wantCalls)
		}
	}

	p := ptr.To([]byte{1})
	check(nil, nil, true, 0)
	check(nil, p, false, 0)
	check(p, nil, false, 0)
	check(p, p, true, 1)
	check(p, ptr.To([]byte{1}), true, 1)
	check(p, ptr.To([]byte{2}), false, 1)
}
