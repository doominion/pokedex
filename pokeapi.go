package main

import (
	"errors"
	"io"
	"fmt"
	"net/http"
	"encoding/json"
	"pokedex/internal/pokecache"
	"time"
	"math"
	"math/rand"
)

type ApplicationState struct {
	Cache *pokecache.Cache
	PokemonsBag map[string]pokemonDetails
	ApiBase string
	BaseLocationUrl string
	PreviousLocationsPage string
	NextLocationsPage string
	PokemonEndpoint string
}

type apiResponse struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []locationResponse `json:"results"`
}

type locationResponse struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type locationDetails struct {
	PokemonEncounters []struct {
		Pokemon pokemonData `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type pokemonData struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type pokemonDetails struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
}

func (s *ApplicationState) GetLocations(page string) ([]locationResponse, error) {
	var response apiResponse
	if found := s.Cache.Get(page, &response); found {
		s.NextLocationsPage = response.Next
		s.PreviousLocationsPage = response.Previous
		return response.Results, nil
	}

	resp, err := http.Get(page)
	if (err != nil) {
		return []locationResponse{}, fmt.Errorf("Error fetching locations: %v", err)
		// return nil, errors.New("Error fetching locations", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return []locationResponse{}, fmt.Errorf("Non-200 response code: %d", resp.StatusCode)
		// return nil, errors.New("Non-200 response code", nil)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return []locationResponse{}, fmt.Errorf("Error reading response body: %v", err)
		// return nil, errors.New("Error reading response body", err)
	}

	err = json.Unmarshal(data, &response)
	if( err != nil) {
		return []locationResponse{}, fmt.Errorf("Error parsing JSON: %v", err)
		// return nil, errors.New("Error parsing JSON", err)
	}
	
	fmt.Printf("Fetched %s page\n", page)
	fmt.Printf("Next page: %s\n", response.Next)
	fmt.Printf("Previous page: %s\n", response.Previous)

	s.NextLocationsPage = response.Next
	s.PreviousLocationsPage = response.Previous
	s.Cache.Add(page, data)

	return response.Results, nil
}

func (s *ApplicationState) NextPage() ([]locationResponse, error) {
	if s.NextLocationsPage == "" {
		return []locationResponse{}, errors.New("Already on the first page")
	}
	return s.GetLocations(s.NextLocationsPage)
}

func (s *ApplicationState) PreviousPage() ([]locationResponse, error) {
	if s.PreviousLocationsPage == "" {
		return []locationResponse{}, errors.New("Already on the first page")
	}
	return s.GetLocations(s.PreviousLocationsPage)
}

func (s *ApplicationState) InitState() {
	s.Cache = pokecache.NewCache(30 *  time.Second)
	s.ApiBase = "https://pokeapi.co/api/v2/"
	s.BaseLocationUrl = s.ApiBase + "location-area/"
	s.PreviousLocationsPage = s.BaseLocationUrl
	s.NextLocationsPage = s.BaseLocationUrl
	s.PokemonEndpoint = s.ApiBase + "pokemon/"
	s.PokemonsBag = make(map[string]pokemonDetails)
}

func (s *ApplicationState) ExploreLocation(locationId string) ([]string, error) {
	if locationId == "" {
		return nil, errors.New("Location ID cannot be empty")
	}
	locationUrl := s.BaseLocationUrl + locationId
	var locationData locationDetails
	if found := s.Cache.Get(locationUrl, &locationData); found {
		return s.getPokemons(locationData), nil
	}

	response, err := http.Get(locationUrl)
	if err != nil {
		return nil, fmt.Errorf("Error fetching location data: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Non-200 response code: %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v", err)
	}

	err = json.Unmarshal(data, &locationData)
	if err != nil {
		return nil, fmt.Errorf("Error parsing JSON: %v", err)
	}

	s.Cache.Add(locationUrl, data)
	return s.getPokemons(locationData), nil
}

func (s *ApplicationState) getPokemons(locationDetails locationDetails) []string {
	var pokemons []string
	for _, encounter := range locationDetails.PokemonEncounters {
		pokemons = append(pokemons, encounter.Pokemon.Name)
	}
	return pokemons
}

func (s *ApplicationState) CatchPokemon(pokemonName string) (bool, error) {
	if pokemonName == "" {
		return false, errors.New("Pokemon name cannot be empty")
	}

	pokemonUrl := s.PokemonEndpoint + pokemonName
	var pokemonDetails pokemonDetails
	if found := s.Cache.Get(pokemonUrl, &pokemonDetails); found {
		return s.tryCatch(pokemonDetails), nil
	}

	response, err := http.Get(pokemonUrl)
	if err != nil {
		return false, fmt.Errorf("Error fetching pokemon details: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Non-200 response code: %d", response.StatusCode)
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return false, fmt.Errorf("Error reading response body: %v", err)
	}

	err = json.Unmarshal(data, &pokemonDetails)
	if err != nil {
		return false, fmt.Errorf("Error parsing JSON: %v", err)
	}

	s.Cache.Add(pokemonUrl, data)
	return s.tryCatch(pokemonDetails), nil
}

func (p *pokemonDetails) PrintDetails() {
	fmt.Printf("ID: %d\n", p.ID)
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Base Experience: %d\n", p.BaseExperience)
	fmt.Printf("Height: %d\n", p.Height)
}

func (s *ApplicationState) tryCatch(pokemonDetails pokemonDetails) bool {
	catchChance := 1 / (1 + math.Exp((float64(pokemonDetails.BaseExperience) - 80) / 25))

	roll := rand.Float64()
	if roll <= catchChance {
		s.PokemonsBag[pokemonDetails.Name] = pokemonDetails
		return true
	}
	return false
}