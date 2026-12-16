package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ExploreLocation(locationName string) (Location, error) {
	url := baseURL + "/location-area/" + locationName

	if val, exists := c.cache.Get(url); exists {
		var locationResp Location
		err := json.Unmarshal(val, &locationResp)
		if err != nil {
			return Location{}, err
		}
		return locationResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Location{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return Location{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 299 {
		return Location{}, fmt.Errorf("unexpected status: %s", res.Status)
	}

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return Location{}, err
	}

	var locationData Location
	err = json.Unmarshal(data, &locationData)
	if err != nil {
		return Location{}, err
	}
	c.cache.Add(url, data)

	return locationData, nil
}
