package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) GetPokemon(pokemonURL string) (RespPokemon, error) {
	resp, err := c.httpClient.Get(pokemonURL)
	if err != nil {
		return RespPokemon{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return RespPokemon{}, fmt.Errorf("failed to fetch pokemon: %s", resp.Status)
	}

	var pokemonResp RespPokemon
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(&pokemonResp); err != nil {
		return RespPokemon{}, fmt.Errorf("failed to decode pokemon response: %v", err)
	}

	return pokemonResp, nil
}
