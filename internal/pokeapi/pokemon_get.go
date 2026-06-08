package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(url string) (Pokemon, error) {
	val, exists := c.cache.Get(url)
	if exists {
		var data Pokemon
		valError := json.Unmarshal(val, &data)
		if valError != nil {
			return Pokemon{}, valError
		}
		return data, nil
	}

	res, err := http.Get(url)

	if err != nil {
		return Pokemon{}, err
	}
	if res.StatusCode > 299 {
		return Pokemon{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}
	var data Pokemon
	responseErr := json.Unmarshal(body, &data)
	if responseErr != nil {
		return Pokemon{}, responseErr
	}
	c.cache.Add(url, body)
	return data, nil
}
