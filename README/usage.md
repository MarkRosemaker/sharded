```bash
go get github.com/MarkRosemaker/sharded
```

```go
package main

import (
	"fmt"

	"github.com/MarkRosemaker/sharded"
)

func main() {
	m := sharded.NewStringMap[int]()

	m.Set("key", 3)

	v, ok := m.Get("key")
	fmt.Println(v, ok) // 3 true

	for k, v := range m.Range {
		fmt.Println(k, v) // key 3
	}

	m.Delete("key")
	fmt.Println(m.Len()) // 0
}
```

Keys other than strings need a hash function, such as the standard library's:

```go
seed := maphash.MakeSeed() // hash/maphash
names := sharded.NewMap[int, string](func(id int) uint64 {
	return maphash.Comparable(seed, id)
})
```

Two things to know:

- **Do not use the map inside a loop over `Range`.** The loop holds a shard's lock, so that can deadlock. Collect the keys first, then change them.
- **Each call is safe on its own, two in a row are not one step.** Between a `Get` and a `Set`, another goroutine may change the key.
