package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocationData(location string) (RespLocation, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + location

	var locationResp RespLocation
	if data, isCached := c.cache.Get(url); isCached {
		err := json.Unmarshal(data, &locationResp)
		if err != nil {
			return RespLocation{}, fmt.Errorf("error decoding the data: %w", err)
		}
		return locationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocation{}, fmt.Errorf("error creating the request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocation{}, fmt.Errorf("error with the request: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return RespLocation{}, fmt.Errorf("error reading the data %w", err)
	}

	err = json.Unmarshal(data, &locationResp)
	if err != nil {
		return RespLocation{}, fmt.Errorf("error decoding the data: %w", err)
	}
	c.cache.Add(url, data)
	return locationResp, nil
}
