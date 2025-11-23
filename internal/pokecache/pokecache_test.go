package pokecache

import (
	"testing"
	"fmt"
	"time"
	"reflect"
)

func TestNewCache(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)
	var testCache Cache

	if reflect.TypeOf(cache) != reflect.TypeOf(testCache) {
		t.Error("Did not return Cache struct")
	}

	if cache.Items == nil {
		t.Error("No Items in Cache")
	}
}

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key: %s", c.key)
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value: %v", c.val)
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
