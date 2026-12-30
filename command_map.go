package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type commandMapReturn struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		Url  string `json:"url"`
	} `json:"results"`
}

var ifFirstRun bool = true
var nextUrl string

var previousUrl string

func commandMap(cfg *config, args []string) error {
	var url string
	if ifFirstRun {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = nextUrl
	}

	var body []byte
	var err error

	b, ok := cache.Get(url)
	if ok {
		body = b
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		if res.StatusCode > 299 {
			return fmt.Errorf("PokeAPI returned status code %d", res.StatusCode)
		}
	}

	var data commandMapReturn
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}
	if !ok {
		cache.Add(url, body)
	}

	nextUrl = data.Next
	ifFirstRun = false

	if !ifFirstRun && data.Previous != nil {
		previousUrl = *data.Previous
	}

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, args []string) error {
	if ifFirstRun {
		fmt.Println("you're on the first page")
		return nil
	}
	if previousUrl == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	var body []byte
	var err error

	b, ok := cache.Get(previousUrl)
	if ok {
		body = b
	} else {
		res, err := http.Get(previousUrl)
		if err != nil {
			return err
		}
		defer res.Body.Close()
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		if res.StatusCode > 299 {
			return fmt.Errorf("PokeAPI returned status code %d", res.StatusCode)
		}
	}

	var data commandMapReturn
	err = json.Unmarshal(body, &data)
	if err != nil {
		return err
	}
	if !ok {
		cache.Add(previousUrl, body)
	}

	if data.Previous != nil {
		previousUrl = *data.Previous
	}
	if data.Next != "" {
		nextUrl = data.Next
	}

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}
	return nil
}
