package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://pokeapi.co/api/v2/location-area",
			val: []byte(`{"count":1054}`),
		},
		{
			key: "https://pokeapi.co/api/v2/location-area?offset=20&limit=20",
			val: []byte(`{"count":1054,"next":"page3"}`),
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
	}

	for _, c := range cases {
		got, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("expected key %s to be present in cache", c.key)
			continue
		}
		if !bytes.Equal(got, c.val) {
			t.Errorf("expected value %s for key %s, got %s", string(c.val), c.key, string(got))
		}
	}
}

func TestCacheMissingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	got, ok := cache.Get("missing-key")
	if ok {
		t.Errorf("expected ok=false for missing key, got true")
	}
	if got != nil {
		t.Errorf("expected nil slice for missing key, got %v", got)
	}
}

func TestCacheReplaceValueKeepsOtherKeys(t *testing.T) {
	cache := NewCache(5 * time.Second)

	keyA := "key-a"
	keyB := "key-b"

	cache.Add(keyA, []byte("first-a"))
	cache.Add(keyB, []byte("original-b"))
	cache.Add(keyA, []byte("second-a"))

	gotA, ok := cache.Get(keyA)
	if !ok {
		t.Errorf("expected %s to exist", keyA)
	} else if !bytes.Equal(gotA, []byte("second-a")) {
		t.Errorf("expected replaced value %s, got %s", "second-a", string(gotA))
	}

	gotB, ok := cache.Get(keyB)
	if !ok {
		t.Errorf("expected %s to still exist", keyB)
	} else if !bytes.Equal(gotB, []byte("original-b")) {
		t.Errorf("expected %s to remain %s, got %s", keyB, "original-b", string(gotB))
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 20 * time.Millisecond
	const waitTime = baseTime + 30*time.Millisecond

	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	if _, ok := cache.Get("https://example.com"); !ok {
		t.Errorf("expected key to exist immediately after Add")
	}

	time.Sleep(waitTime)

	if _, ok := cache.Get("https://example.com"); ok {
		t.Errorf("expected key to be reaped after interval elapsed")
	}
}

func TestReapLoopKeepsFreshEntries(t *testing.T) {
	const interval = 60 * time.Millisecond

	cache := NewCache(interval)
	cache.Add("old-key", []byte("old"))

	time.Sleep(interval + 20*time.Millisecond)
	cache.Add("fresh-key", []byte("fresh"))

	if _, ok := cache.Get("old-key"); ok {
		t.Errorf("expected old-key to be reaped")
	}
	if got, ok := cache.Get("fresh-key"); !ok {
		t.Errorf("expected fresh-key to still be present")
	} else if !bytes.Equal(got, []byte("fresh")) {
		t.Errorf("expected fresh-key value 'fresh', got %s", string(got))
	}
}
