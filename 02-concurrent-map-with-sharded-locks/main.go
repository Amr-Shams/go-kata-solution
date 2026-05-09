package main

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

type SharedMap[key comparable, value any] struct {
	m map[key]value
	sync.RWMutex
}
type ConcurrentMap[key comparable, value any] struct {
	shards       []SharedMap[key, value]
	ShardingFunc func(key key) uint32
}

func NewConcurrentMap[Key comparable, Value any](maxShards int, shardingFunc func(key Key) uint32) *ConcurrentMap[Key, Value] {
	shards := make([]SharedMap[Key, Value], maxShards)
	for i := range shards {
		shards[i] = SharedMap[Key, Value]{
			m: make(map[Key]Value),
		}
	}
	return &ConcurrentMap[Key, Value]{
		shards:       shards,
		ShardingFunc: shardingFunc,
	}
}

func (c *ConcurrentMap[Key, Value]) GetShard(key Key) *SharedMap[Key, Value] {
	return &c.shards[c.ShardingFunc(key)%uint32(len(c.shards))]
}
func (c *ConcurrentMap[Key, Value]) Delete(key Key) {
	shard := c.GetShard(key)
	shard.Lock()
	delete(shard.m, key)
	shard.Unlock()
}

func (c *ConcurrentMap[Key, Value]) GetOrSet(key Key, val Value) Value {
	shard := c.GetShard(key)
	shard.Lock()
	v, ok := shard.m[key]
	if !ok {
		shard.m[key] = val
		v = val
	}
	shard.Unlock()
	return v
}

func (c *ConcurrentMap[Key, Value]) Set(key Key, val Value) {
	shard := c.GetShard(key)
	shard.Lock()
	shard.m[key] = val
	shard.Unlock()
}

func (c *ConcurrentMap[Key, Value]) Get(key Key) (Value, bool) {
	shard := c.GetShard(key)
	shard.RLock()
	val, ok := shard.m[key]
	shard.RUnlock()
	return val, ok
}

func (c *ConcurrentMap[key, value]) Keys() []key {
	var (
		results [][]key
	)
	g := errgroup.Group{}
	results = make([][]key, len(c.shards))

	for i := range c.shards {
		g.Go(func() error {
			c.shards[i].RLock()
			result := make([]key, 0)
			for k := range c.shards[i].m {
				result = append(result, k)
			}
			results[i] = result
			c.shards[i].RUnlock()
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil
	}
	// normalize the results
	keys := make([]key, 0)
	for _, result := range results {
		keys = append(keys, result...)
	}
	return keys

}
