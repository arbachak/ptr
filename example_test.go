package ptr_test

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/arbachak/ptr"
)

func ExampleTo() {
	p := ptr.To(42)
	p64 := ptr.To[int64](42)
	fmt.Printf("%T %d\n", p, *p)
	fmt.Printf("%T %d\n", p64, *p64)
	// Output:
	// *int 42
	// *int64 42
}

func ExampleTo_callback() {
	printResult := func(f func(int) *int) {
		fmt.Println(*f(7))
	}
	printResult(ptr.To[int])
	// Output: 7
}

func ExampleFrom() {
	p := ptr.To(42)
	var n *int
	fmt.Println(ptr.From(p))
	fmt.Println(ptr.From(n))
	// Output:
	// 42
	// 0
}

func ExampleFromOr() {
	p := ptr.To(42)
	var n *int
	fmt.Println(ptr.FromOr(p, 100))
	fmt.Println(ptr.FromOr(n, 100))
	// Output:
	// 42
	// 100
}

func ExampleEqual() {
	p := ptr.To(42)
	var n *int
	fmt.Println(ptr.Equal(p, ptr.To(42)))
	fmt.Println(ptr.Equal(n, ptr.To(0)))
	// Output:
	// true
	// false
}

func ExampleEqualFunc() {
	a := ptr.To("Go")
	b := ptr.To("go")
	fmt.Println(ptr.EqualFunc(a, b, strings.EqualFold))
	// Output: true
}

func ExampleClone() {
	p := ptr.To(42)
	q := ptr.Clone(p)
	*q = 100
	fmt.Println(*p, *q)
	// Output: 42 100
}

func ExampleMap() {
	p := ptr.To(42)
	var n *int
	fmt.Printf("%q\n", *ptr.Map(p, strconv.Itoa))
	fmt.Println(ptr.Map(n, strconv.Itoa))
	// Output:
	// "42"
	// <nil>
}
