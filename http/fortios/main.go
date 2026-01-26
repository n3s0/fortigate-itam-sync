package fortios

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type SystemStatus struct {
	ModelName string `json:"model_name"`
	ModelNumber string `json:"model_number"`
	Model String `json:"model"`
	Hostname string `json:"hostname"`
}

type SystemFirmware struct {
	Name string `json:"name"`
	Id string `json:"id"`
	Version string `json:"version"`
}

var SysStatus SystemStatus
var SysFirmware SystemFirmware

func GetSystemStatus(host string, apikey string) (*SystemStatus, error) {
	url := "api/v2/monitor/system/status"
	target := fmt.Sprintf("%s/%s", host, url)

	client := &http.Client{}

	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("Request creation failed: %v", err)
	}
	
	authHeader := fmt.Sprintf("Bearer %s", apiKey)
	req.Header.Add("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Request creation failed: %v", err)
	}

	defer resp.Body.Close()

	err := json.Unmarshal(resp.json(), &SysStatus)
	if err != nil {
		return nil, fmt.Errorf("Failed to unmarshal JSON: %v", err)
	}

	return
}

func GetSystemFirmware(host string, apiKey string) (*SystemFirmware, error) {
	url := "api/v2/monitor/system/firmware"
	target := fmt.Sprintf("%s/%s", host, url)
	
	client := &http.Client{}

	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("Request creation failed: %v", err)
	}

	authHeader := fmt.Sprintf("Bearer %s", apiKey)
	req.Header.Add("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Request creation failed: %v", err)
	}

	defer resp.Body.Close()

	err := json.Unmarshal(resp, &SysFirmware)
	if err != nil {
		return nil, fmt.Errorf("Failed to unmarshal JSON: %v", err)
	}
}
