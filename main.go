package main

import (
	"fmt"
	"pathao-testing/client"
)

func main() {
	fmt.Println("Issuing access token from Pathao...")
	token, err := client.IssueAccessToken()
	if err != nil {
		fmt.Println("❌ Failed to get token:", err)
		return
	}

	fmt.Println("Access Token:", token.AccessToken)
	fmt.Println("Refresh Token:", token.RefreshToken)
	fmt.Println("Expires in:", token.ExpiresIn)

	// fmt.Println("\nCreating a store...")
	// err = client.CreateStore(token.AccessToken)
	// if err != nil {
	// 	fmt.Println("❌ Failed to create store:", err)
	// 	return
	// }

	fmt.Println("\nFetching master data...")

	// Get Cities
	err = client.GetCityList(token.AccessToken)
	if err != nil {
		fmt.Println("Error getting cities:", err)
	}

	// Example: Fetch zones for city_id = 1
	err = client.GetZoneList(token.AccessToken, 1)
	if err != nil {
		fmt.Println("Error getting zones:", err)
	}

	// Example: Fetch areas for zone_id = 2
	err = client.GetAreaList(token.AccessToken, 2)
	if err != nil {
		fmt.Println("Error getting areas:", err)
	}

}
