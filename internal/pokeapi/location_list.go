package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocation(pageURL string) (RespShallowLocations, error) {

	var locationsResp RespShallowLocations
	if data, isCached := c.cache.Get(pageURL); isCached {
		err := json.Unmarshal(data, &locationsResp)
		if err != nil {
			return RespShallowLocations{}, fmt.Errorf("Error decoding the json: %w", err)
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("error creating the request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("error with the request: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("error reading the data: %w", err)
	}

	err = json.Unmarshal(data, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("error decoding the json: %w", err)
	}
	c.cache.Add(pageURL, data)

	return locationsResp, nil
}
