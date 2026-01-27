package fortios

import (
	"encoding/json"
	"io"
	"fmt"
	"net/http"
	"crypto/tls"
)

type SystemStatus struct {
	Results SystemStatusResults `json:"results"`
	Serial string `json:"serial"`
}

type SystemStatusResults struct{
	ModelName string `json:"model_name"`
	ModelNumber string `json:"model_number"`
	Model string `json:"model"`
	Hostname string `json:"hostname"`
}

type SystemFirmware struct {
	Results SystemFirmwareResults `json:"results"`
	Serial string `json:"serial"`
}

type SystemFirmwareResults struct {
	Current SystemFirmwareResultsCurrent `json:"current"`
}

type SystemFirmwareResultsCurrent struct {
	Name string `json:"name"`
	Id string `json:"id"`
	Version string `json:"version"`
	Major int `json:"major"`
	Minor int `json:"minor"`
	Patch int `json:"patch"`
	Build int `json:"build"`
	PlatformId string `json:"platform-id"`
	Maturity string `json:"maturity"`
}


func GetSystemStatus(host string, apiKey string) (SystemStatus, error) {
	url := "api/v2/monitor/system/status"
	target := fmt.Sprintf("%s/%s", host, url)

	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	client := &http.Client{Transport: transport}

	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("Request creation failed: %v\n", err)
	}
	
	authHeader := fmt.Sprintf("Bearer %s", apiKey)
	req.Header.Add("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("Request creation failed: %v\n", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("Could not read io stream: %v\n", err)
	}

	var systemStatus SystemStatus
	
	err = json.Unmarshal(body, &systemStatus)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("Failed to unmarshal JSON: %v\n", err)
	}

	return systemStatus, nil
}

func GetSystemFirmware(host string, apiKey string) (SystemFirmware, error) {
	url := "api/v2/monitor/system/firmware"
	target := fmt.Sprintf("%s/%s", host, url)
	
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}

	client := &http.Client{Transport: transport}
	
	req, err := http.NewRequest(http.MethodGet, target, nil)
	if err != nil {
		return SystemFirmware{}, fmt.Errorf("Request creation failed: %v", err)
	}

	authHeader := fmt.Sprintf("Bearer %s", apiKey)
	req.Header.Add("Authorization", authHeader)

	resp, err := client.Do(req)
	if err != nil {
		return SystemFirmware{}, fmt.Errorf("Request creation failed: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return SystemFirmware{}, fmt.Errorf("Could not read io stream: %v\n", err)
	}

	var systemFirmware SystemFirmware
	err = json.Unmarshal(body, &systemFirmware)
	if err != nil {
		return SystemFirmware{}, fmt.Errorf("Failed to unmarshal JSON: %v", err)
	}

	return systemFirmware, nil
}
