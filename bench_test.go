package sharded_test

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"sync"
	"testing"

	"github.com/MarkRosemaker/sharded"
)

type store interface {
	Get(key string) (int, bool)
	Set(key string, value int)
}

type mutexMap struct {
	mu sync.Mutex
	m  map[string]int
}

func (m *mutexMap) Get(key string) (int, bool) {
	m.mu.Lock()
	v, ok := m.m[key]
	m.mu.Unlock()

	return v, ok
}

func (m *mutexMap) Set(key string, value int) {
	m.mu.Lock()
	m.m[key] = value
	m.mu.Unlock()
}

type rwMutexMap struct {
	mu sync.RWMutex
	m  map[string]int
}

func (m *rwMutexMap) Get(key string) (int, bool) {
	m.mu.RLock()
	v, ok := m.m[key]
	m.mu.RUnlock()

	return v, ok
}

func (m *rwMutexMap) Set(key string, value int) {
	m.mu.Lock()
	m.m[key] = value
	m.mu.Unlock()
}

type syncMap struct{ m sync.Map }

func (m *syncMap) Get(key string) (int, bool) {
	v, ok := m.m.Load(key)
	if !ok {
		return 0, false
	}

	return v.(int), true
}

func (m *syncMap) Set(key string, value int) { m.m.Store(key, value) }

// BenchmarkMap reads and writes 65,536 keys from every core at once, in this map and in the usual others.
func BenchmarkMap(b *testing.B) {
	keys := make([]string, 1<<16)
	for i := range keys {
		keys[i] = strconv.Itoa(i)
	}

	for _, writes := range []int{0, 10, 50, 100} {
		for _, c := range []struct {
			name string
			m    store
		}{
			{"sharded", sharded.NewStringMap[int]()},
			{"mutex", &mutexMap{m: map[string]int{}}},
			{"rwmutex", &rwMutexMap{m: map[string]int{}}},
			{"syncmap", &syncMap{}},
		} {
			for i, k := range keys {
				c.m.Set(k, i)
			}

			b.Run(fmt.Sprintf("writes=%d%%/%s", writes, c.name), func(b *testing.B) {
				b.ReportAllocs()
				b.RunParallel(func(pb *testing.PB) {
					i, op := rand.IntN(len(keys)), rand.IntN(100)
					for pb.Next() {
						i, op = (i+7919)%len(keys), (op+37)%100
						if op < writes {
							c.m.Set(keys[i], i)
						} else {
							c.m.Get(keys[i])
						}
					}
				})
			})
		}
	}
}
