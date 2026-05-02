package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListLocation(pageURL string) (RespShallowLocations, error) {
	req, err := http.NewRequest("GET", pageURL, nil)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("Error creating the request: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("Error with the request: %w", err)
	}
	defer res.Body.Close()

	var locationsResp RespShallowLocations
	err = json.NewDecoder(res.Body).Decode(&locationsResp)
	if err != nil {
		return RespShallowLocations{}, fmt.Errorf("Error decoding the json: %w", err)
	}
	fmt.Println(locationsResp)

	return locationsResp, nil
}
