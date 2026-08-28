package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowLocations, error) {
	url := baseURL + "/location-area/"
	if pageURL != nil {
		url = *pageURL
	}
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RespShallowLocations{}, fmt.Errorf("failed to fetch locations: %s", resp.Status)
	}

	var locationsResp RespShallowLocations
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&locationsResp); err != nil {
		return RespShallowLocations{}, fmt.Errorf("failed to decode locations response: %v", err)
	}

	return locationsResp, nil
}
