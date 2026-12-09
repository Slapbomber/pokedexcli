package main

import "fmt"

func commandMap(cfg *config) error {
	return mapHelper(cfg, cfg.nextURL)
}

func commandMapb(cfg *config) error {
	if cfg.previousURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	return mapHelper(cfg, cfg.previousURL)

}

func mapHelper(cfg *config, url *string) error {
	locations, err := cfg.client.GetLocations(url)
	if err != nil {
		return err
	}

	cfg.nextURL = locations.Next
	cfg.previousURL = locations.Previous

	for _, result := range locations.Results {
		fmt.Println(result.Name)
	}

	return nil

}
