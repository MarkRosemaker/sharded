package sharded_test

import (
	"fmt"
	"hash/maphash"
	"maps"
	"slices"

	"github.com/MarkRosemaker/sharded"
)

func ExampleNewStringMap() {
	m := sharded.NewStringMap[int]()
	m.Set("key", 3)

	v, ok := m.Get("key")
	fmt.Println(v, ok)

	m.Delete("key")
	fmt.Println(m.Len())
	// Output:
	// 3 true
	// 0
}

// Keys other than strings need a hash function, such as maphash's.
func ExampleNewMap() {
	seed := maphash.MakeSeed()
	names := sharded.NewMap[int, string](func(id int) uint64 { return maphash.Comparable(seed, id) })

	names.Set(7, "Ada")
	fmt.Println(names.Get(7))
	// Output: Ada true
}

func ExampleMap_Range() {
	m := sharded.NewStringMap[int]()
	m.Set("a", 1)
	m.Set("b", 2)

	fmt.Println(slices.Sorted(maps.Keys(maps.Collect(m.Range))))
	// Output: [a b]
}
