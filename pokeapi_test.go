package main

import (
	"testing"
	"math/rand"
)

// MockCache implements pokecache.Cache interface for testing
type MockCache struct {
	store map[string][]byte
}

func (m *MockCache) Add(key string, value []byte) {
	m.store[key] = value
}

func (m *MockCache) Get(key string, v interface{}) bool {
	_, ok := m.store[key]
	if !ok {
		return false
	}
	return true
}

func TestInitState(t *testing.T) {
	var s ApplicationState
	s.InitState()
	if s.Cache == nil {
		t.Error("Cache should be initialized")
	}
	if s.ApiBase == "" || s.BaseLocationUrl == "" || s.PokemonEndpoint == "" {
		t.Error("API URLs should be initialized")
	}
	if s.PokemonsBag == nil {
		t.Error("PokemonsBag should be initialized")
	}
}

func TestGetPokemons(t *testing.T) {
	s := ApplicationState{}
	loc := locationDetails{
		PokemonEncounters: []struct {
			Pokemon pokemonData `json:"pokemon"`
		}{
			{Pokemon: pokemonData{Name: "pikachu"}},
			{Pokemon: pokemonData{Name: "bulbasaur"}},
		},
	}
	result := s.getPokemons(loc)
	if len(result) != 2 || result[0] != "pikachu" || result[1] != "bulbasaur" {
		t.Errorf("Expected [pikachu bulbasaur], got %v", result)
	}
}

func TestCatchPokemon_EmptyName(t *testing.T) {
	s := ApplicationState{}
	_, err := s.CatchPokemon("")
	if err == nil {
		t.Error("Expected error for empty pokemon name")
	}
}

func TestTryCatch(t *testing.T) {
	s := ApplicationState{PokemonsBag: make(map[string]pokemonDetails)}
	p := pokemonDetails{Name: "testmon", BaseExperience: 50}
	rand.Seed(1) // deterministic
	caught := s.tryCatch(p)
	if !caught {
		t.Error("Expected pokemon to be caught")
	}
	if _, ok := s.PokemonsBag["testmon"]; !ok {
		t.Error("Pokemon should be added to bag")
	}
}

func TestPrintDetails(t *testing.T) {
	p := pokemonDetails{ID: 1, Name: "pikachu", BaseExperience: 112, Height: 4}
	// Just ensure it doesn't panic
	p.PrintDetails()
}

func TestExploreLocation_EmptyID(t *testing.T) {
	s := ApplicationState{}
	_, err := s.ExploreLocation("")
	if err == nil {
		t.Error("Expected error for empty location ID")
	}
}

func TestNextPage_NoNext(t *testing.T) {
	s := ApplicationState{NextLocationsPage: ""}
	_, err := s.NextPage()
	if err == nil {
		t.Error("Expected error when no next page")
	}
}

func TestPreviousPage_NoPrev(t *testing.T) {
	s := ApplicationState{PreviousLocationsPage: ""}
	_, err := s.PreviousPage()
	if err == nil {
		t.Error("Expected error when no previous page")
	}
}