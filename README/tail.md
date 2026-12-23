## Benchmarks

`go test -bench .` compares it with the usual alternatives. Nanoseconds per operation, with 65,536 string keys on four cores of an Intel Xeon at 2.1 GHz and Go 1.27:

| Writes | sharded | `sync.Mutex` | `sync.RWMutex` | `sync.Map` |
| --- | --- | --- | --- | --- |
| none | 28 | 133 | 106 | 33 |
| 10% | 38 | 168 | 106 | 44 |
| 50% | 46 | 237 | 156 | 90 |
| all | 53 | 244 | 296 | 107 |

The article compares six designs.

## Why This Design?

- A single mutex becomes a major bottleneck under concurrency.
- `sync.RWMutex` helps less than expected, as its readers still share a counter, and loses when every call writes.
- `sync.Map` reads about as fast, but takes twice as long to write, allocates at each write, and is not typed.
- Sharded maps with per-shard locks provide the best balance for general use. A map that one goroutine uses at a time needs none of this.
