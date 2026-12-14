package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowlocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if cachedEntry, exists := c.cache.Get(url); exists {
		locationsResp := RespShallowlocations{}
		err := json.Unmarshal(cachedEntry, &locationsResp)
		if err != nil {
			return RespShallowlocations{}, err
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowlocations{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowlocations{}, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return RespShallowlocations{}, fmt.Errorf("Unexpected status: %s", res.Status)
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return RespShallowlocations{}, err
	}
	locationsResp := RespShallowlocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowlocations{}, err
	}
	c.cache.Add(url, dat)
	return locationsResp, nil
}
