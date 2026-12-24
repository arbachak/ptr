package ptr_test

import (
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
