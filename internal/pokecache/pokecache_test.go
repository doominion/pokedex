package pokecache

import (
	"testing"
	"time"
	"encoding/json"
)

func TestCache_Get_ExistingKeyValidJSON(t *testing.T) {
	cache := NewCache(1 * time.Second)
	type testStruct struct {
		Name string
	}
	val := testStruct{Name: "Pikachu"}
	b, err := json.Marshal(val)
	if err != nil {
		t.Fatalf("failed to marshal value: %v", err)
	}
	cache.Add("poke", b)

	var result testStruct
	ok := cache.Get("poke", &result)
	if !ok {
		t.Errorf("expected Get to return true for existing key")
	}
	if result.Name != "Pikachu" {
		t.Errorf("expected Name to be 'Pikachu', got %s", result.Name)
	}
}

func TestCache_Get_NonExistingKey(t *testing.T) {
	cache := NewCache(1 * time.Second)
	var result interface{}
	ok := cache.Get("missing", &result)
	if ok {
		t.Errorf("expected Get to return false for missing key")
	}
}

func TestCache_Get_InvalidJSON(t *testing.T) {
	cache := NewCache(1 * time.Second)
	cache.Add("bad", []byte("{invalid json"))
	var result interface{}
	ok := cache.Get("bad", &result)
	if ok {
		t.Errorf("expected Get to return false for invalid JSON")
	}
}