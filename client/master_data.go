package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Shared base URL
// const baseURL = "https://courier-api-sandbox.pathao.com"

// 🔹 1. Get Cities (no body needed)
func GetCityList(accessToken string) error {
	url := baseURL + "/aladdin/api/v1/city-list"

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("\n🔹 Cities List:")
	fmt.Println(string(body))
	return nil
}

// 🔹 2. Get Zones by city_id
func GetZoneList(accessToken string, cityID int) error {
	url := baseURL + "/aladdin/api/v1/zone-list"

	payload := map[string]int{"city_id": cityID}
	jsonData, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("\n🔸 Zones in city_id", cityID)
	fmt.Println(string(body))
	return nil
}

// 🔹 3. Get Areas by zone_id
func GetAreaList(accessToken string, zoneID int) error {
	url := baseURL + "/aladdin/api/v1/area-list"

	payload := map[string]int{"zone_id": zoneID}
	jsonData, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Println("\n🟠 Areas in zone_id", zoneID)
	fmt.Println(string(body))
	return nil
}
