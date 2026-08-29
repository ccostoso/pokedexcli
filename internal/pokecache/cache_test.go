package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	cases := []struct {
		key   string
		value []byte
	}{
		{
			key:   "foo",
			value: []byte("bar"),
		},
	}

	for _, c := range cases {
		cache := NewCache(10 * time.Second)
		cache.Add(c.key, c.value)

		retrievedValue, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected key %q to be present in cache", c.key)
		}
		if string(retrievedValue) != string(c.value) {
			t.Errorf("expected value %q for key %q; got %q", c.value, c.key, retrievedValue)
		}
	}
}

func TestCacheExpiration(t *testing.T) {
	cache := NewCache(1 * time.Second)

	key := "foo"
	value := []byte("bar")
	cache.Add(key, value)

	// Wait for the cache entry to expire
	time.Sleep(2 * time.Second)

	_, ok := cache.Get(key)
	if ok {
		t.Errorf("expected key %q to be expired from cache", key)
	}
}
