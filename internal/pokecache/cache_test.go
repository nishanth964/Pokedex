package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("pikachu", []byte("electric"))
	cache.Add("bulbasaur", []byte("grass"))

	// Test retrieving pikachu
	val, ok := cache.Get("pikachu")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(val) != "electric" {
		t.Errorf("expected electric, got %s", string(val))
	}

	// Test retrieving bulbasaur
	val, ok = cache.Get("bulbasaur")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(val) != "grass" {
		t.Errorf("expected grass, got %s", string(val))
	}
}

func TestCacheGetMissingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	val, ok := cache.Get("charmander")

	if ok {
		t.Fatal("expected key not to exist")
	}

	if val != nil {
		t.Errorf("expected nil, got %v", val)
	}
}

func TestCacheReplace(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("pikachu", []byte("electric"))
	cache.Add("pikachu", []byte("new value"))

	val, ok := cache.Get("pikachu")

	if !ok {
		t.Fatal("expected key to exist")
	}

	if string(val) != "new value" {
		t.Errorf("expected new value, got %s", string(val))
	}
}
