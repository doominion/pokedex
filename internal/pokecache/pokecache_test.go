package pokecache

import (
	"testing"
	"time"
)

func TestAddAndGet(t *testing.T) {
	cache := NewCache(2 * time.Second)
	key := "testkey"
	value := []byte("testvalue")

	cache.Add(key, value)
	got, ok := cache.Get(key)
	if !ok {
		t.Fatalf("expected key to exist")
	}
	if string(got) != string(value) {
		t.Errorf("expected value %s, got %s", value, got)
	}
}

func TestGetNonExistentKey(t *testing.T) {
	cache := NewCache(2 * time.Second)
	_, ok := cache.Get("missing")
	if ok {
		t.Errorf("expected missing key to return false")
	}
}

func TestCacheExpiry(t *testing.T) {
	cache := NewCache(500 * time.Millisecond)
	key := "expirekey"
	value := []byte("expirevalue")

	cache.Add(key, value)
	time.Sleep(100 * time.Millisecond)
	if _, ok := cache.Get(key); !ok {
		t.Errorf("expected key to exist before expiry")
	}

	// Wait for TTL to expire and reapLoop to run
	time.Sleep(600 * time.Millisecond)
	_, ok := cache.Get(key)
	if ok {
		t.Errorf("expected key to be expired and removed")
	}
}

func TestConcurrentAccess(t *testing.T) {
	cache := NewCache(2 * time.Second)
	key := "concurrent"
	value := []byte("value")

	done := make(chan bool)
	go func() {
		for i := 0; i < 100; i++ {
			cache.Add(key, value)
		}
		done <- true
	}()
	go func() {
		for i := 0; i < 100; i++ {
			cache.Get(key)
		}
		done <- true
	}()
	<-done
	<-done
}