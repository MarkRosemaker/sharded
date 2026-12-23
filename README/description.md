A concurrent map for Go, for programs in which many goroutines read and write the same map, such as an in-memory cache. It spreads its keys over 256 shards, each with its own lock, so goroutines seldom wait for each other: on four cores it is 4 to 5 times faster than a map behind one `sync.Mutex`.

Based on the design from [Shard your locks: benchmarking 6 Go cache designs](https://strebkov.dev/posts/shard-your-locks/).
