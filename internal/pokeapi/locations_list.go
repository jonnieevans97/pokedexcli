package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocations(url string) (apiResponse, error) {
	val, exists := c.cache.Get(url)
	if exists {
		var data apiResponse
		valError := json.Unmarshal(val, &data)
		if valError != nil {
			return apiResponse{}, valError
		}
		return data, nil
	}

	res, err := http.Get(url)

	if err != nil {
		return apiResponse{}, err
	}
	if res.StatusCode > 299 {
		return apiResponse{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return apiResponse{}, err
	}
	var data apiResponse
	responseErr := json.Unmarshal(body, &data)
	if responseErr != nil {
		return apiResponse{}, responseErr
	}
	c.cache.Add(url, body)
	return data, nil
}

func (c *Client) GetLocation(url string) (SingleLocation, error) {

	val, exists := c.cache.Get(url)
	if exists {
		var data SingleLocation
		valError := json.Unmarshal(val, &data)
		if valError != nil {
			return SingleLocation{}, valError
		}
		return data, nil
	}

	res, err := http.Get(url)

	if err != nil {
		return SingleLocation{}, err
	}
	if res.StatusCode > 299 {
		return SingleLocation{}, fmt.Errorf("bad status code: %d", res.StatusCode)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return SingleLocation{}, err
	}
	var data SingleLocation
	responseErr := json.Unmarshal(body, &data)
	if responseErr != nil {
		return SingleLocation{}, responseErr
	}
	c.cache.Add(url, body)
	return data, nil
}
