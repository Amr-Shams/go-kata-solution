package main

import (
	"fmt"
	"testing"
)

func TestConcurrentMap(t *testing.T) {
	shardingFunc := func(key string) uint32 {
		var hash uint32
		for _, char := range key {
			hash = hash*31 + uint32(char)
		}
		return hash
	}

	cm := NewConcurrentMap[string, int](8, shardingFunc)

	// Test Set and Get
	cm.Set("foo", 1)
	val, ok := cm.Get("foo")
	if !ok || val != 1 {
		t.Errorf("Expected 1, got %v", val)
	}

	// Test GetOrSet
	val = cm.GetOrSet("bar", 2)
	if val != 2 {
		t.Errorf("Expected 2, got %v", val)
	}
	val = cm.GetOrSet("bar", 3)
	if val != 2 {
		t.Errorf("Expected 2, got %v", val)
	}

	// Test Delete
	cm.Delete("foo")
	_, ok = cm.Get("foo")
	if ok {
		t.Errorf("Expected foo to be deleted")
	}

	// Test Keys
	cm.Set("a", 1)
	cm.Set("b", 2)
	keys := cm.Keys()
	if len(keys) != 3 { // bar, a, b
		t.Errorf("Expected 3 keys, got %d: %v", len(keys), keys)
	}
}

func TestConcurrentMapLarge(t *testing.T) {
	shardingFunc := func(key string) uint32 {
		var hash uint32
		for _, char := range key {
			hash = hash*31 + uint32(char)
		}
		return hash
	}

	cm := NewConcurrentMap[string, int](16, shardingFunc)

	for i := 0; i < 1000; i++ {
		cm.Set(fmt.Sprintf("key%d", i), i)
	}

	for i := 0; i < 1000; i++ {
		val, ok := cm.Get(fmt.Sprintf("key%d", i))
		if !ok || val != i {
			t.Errorf("Expected %d, got %v", i, val)
		}
	}

	keys := cm.Keys()
	if len(keys) != 1000 {
		t.Errorf("Expected 1000 keys, got %d", len(keys))
	}
}
