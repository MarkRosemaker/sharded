# Roadmap

- **A change in one step:** set a key only where it is missing, or change its value
  under the lock, as for a counter. Today that takes a `Get` and a `Set`, between which
  another goroutine may write.
- **Keys other than strings without a hash function:** `hash/maphash`'s `Comparable`
  hashes any of them. Measure it against FNV-1a first.
