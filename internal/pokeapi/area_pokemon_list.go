package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) ListAreaPokemon(areaURL string) (RespAreaPokemonEncounters, error) {
	resp, err := c.httpClient.Get(areaURL)
	if err != nil {
		return RespAreaPokemonEncounters{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RespAreaPokemonEncounters{}, fmt.Errorf("failed to fetch area pokemon: %s", resp.Status)
	}

	var areaPokemonResp RespAreaPokemonEncounters
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&areaPokemonResp); err != nil {
		return RespAreaPokemonEncounters{}, fmt.Errorf("failed to decode area pokemon response: %v", err)
	}

	return areaPokemonResp, nil
}
