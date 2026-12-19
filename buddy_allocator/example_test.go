package buddy_allocator_test

import (
	"fmt"

	"github.com/pschlump/pluto/buddy_allocator"
)

func Example() {
	a, err := buddy_allocator.New(make([]byte, 1024), 16)
	if err != nil {
		panic(err)
	}
	first, _ := a.Allocate(100)
	second, _ := a.Allocate(200)
	firstSize, _ := a.BlockSize(first)
	secondSize, _ := a.BlockSize(second)
	fmt.Println(first, firstSize)
	fmt.Println(second, secondSize)
	_ = a.Free(first)
	third, _ := a.Allocate(64)
	fmt.Println(third, a.Available(), a.LargestAvailable())
	// Output:
	// 0 128
	// 256 256
	// 0 704 512
}

func ExampleAllocator_Free() {
	a, _ := buddy_allocator.New(make([]byte, 128), 16)
	offset, _ := a.Allocate(20)
	fmt.Println(offset, a.Allocated(), a.Available())
	_ = a.Free(offset)
	fmt.Println(a.Allocated(), a.Available())
	// Output:
	// 0 32 96
	// 0 128
}
