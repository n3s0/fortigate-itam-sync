package netbox

import (
	"encoding/json"
	"io"
	"fmt"
	"net/http"
)

type NetboxDevices struct {
	count int `json:"count"`	
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []NetboxDevicesResults `json:"results"`
}

type NetboxDevicesResults struct {
	Id int `json:"id"`
	Name string `json:"name"`
	Platform NetboxDevicesResultsPlatform `json:"platform"`
	Serial string `json:"serial"`
}

type NetboxDevicesResultsPlatform struct {
	Id int `json:"id"`
	name string `json:"name"`
}

type NetboxPlatforms struct {
	count int `json:"count"`	
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []NetboxPlaformsResults `json:"results"`
}

type NetboxPlatformsResults struct {
	Id int `json:"id"`
	Name string `json:"name"`
}


func GetPlatforms(host string, apiKey string) (NetboxPlatforms, error) {
	url := "api/dcim/platforms/"
	target := fmt.Sprintf("%s/%s", host, url)

	client := &http.Client{}

	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return NetboxPlatforms{}, fmt.Errorf("Request creation failed: %v\n", err)
	}
	
	authHeader := fmt.Sprintf("Bearer %s", apiKey)
	req.Header.Add("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return NetboxPlatforms{}, fmt.Errorf("Request creation failed: %v\n", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return NetboxPlatforms{}, fmt.Errorf("Could not read io stream: %v\n", err)
	}

	var platforms NetboxPlatforms
	
	err = json.Unmarshal(body, &platforms)
	if err != nil {
		return NetboxPlatforms{}, fmt.Errorf("Failed to unmarshal JSON: %v\n", err)
	}

	return platforms, nil
}
