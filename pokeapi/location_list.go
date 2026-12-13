package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) ListLocations(pageURL *string) (RespShallowlocations, error) {
	url := baseURL + "/location-area"
	if pageURL != nil {
		url = *pageURL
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

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return RespShallowlocations{}, err
	}
	locationsResp := RespShallowlocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowlocations{}, err
	}
	return locationsResp, nil
}
