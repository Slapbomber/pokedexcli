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

	locations := LocationResults{}

	if values, ok := c.cache.Get(url); ok {
		if err := json.Unmarshal(values, &locations); err != nil {
			return LocationResults{}, err
		}
		return locations, nil
	} else {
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

		if err := json.Unmarshal(body, &locations); err != nil {
			return LocationResults{}, err
		}

		c.cache.Add(url, body)

		return locations, nil
	}

}
