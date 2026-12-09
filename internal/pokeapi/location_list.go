package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) GetLocations(locationURL *string) (LocationResults, error) {
	url := baseURL
	if locationURL != nil {
		url = *locationURL
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return LocationResults{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResults{}, err
	}
	if res.StatusCode > 299 {
		return LocationResults{}, fmt.Errorf("response failed with status code: %d", res.StatusCode)
	}

	locations := LocationResults{}

	if err := json.Unmarshal(body, &locations); err != nil {
		return LocationResults{}, err
	}

	return locations, nil

}
