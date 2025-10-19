package client

import (
	"encoding/json"
	"fmt"
	"pathao-testing/utils"
)

type CreateStoreRequest struct {
	Name             string `json:"name"`
	ContactName      string `json:"contact_name"`
	ContactNumber    string `json:"contact_number"`
	SecondaryContact string `json:"secondary_contact"`
	OtpNumber        string `json:"otp_number"`
	Address          string `json:"address"`
	CityID           int    `json:"city_id"`
	ZoneID           int    `json:"zone_id"`
	AreaID           int    `json:"area_id"`
}

type CreateStoreResponse struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Code    int    `json:"code"`
	Data    struct {
		StoreName string `json:"store_name"`
	} `json:"data"`
}

func CreateStore(accessToken string) error {
	url := "https://courier-api-sandbox.pathao.com/aladdin/api/v1/stores"

	// ⚠️ Replace with valid city/zone/area IDs from sandbox (you’ll get these via master_data APIs later)
	reqBody := CreateStoreRequest{
		Name:             "Tanmore Test Store",
		ContactName:      "Masum",
		ContactNumber:    "01700000000",
		SecondaryContact: "01500000000",
		OtpNumber:        "01700000000",
		Address:          "House 1, Road 2, Sector 3, Uttara, Dhaka",
		CityID:           1,
		ZoneID:           2,
		AreaID:           3,
	}

	headers := map[string]string{
		"Authorization": "Bearer " + accessToken,
	}

	resBody, err := utils.PostJSON(url, reqBody, headers)
	if err != nil {
		return err
	}

	var res CreateStoreResponse
	err = json.Unmarshal(resBody, &res)
	if err != nil {
		return err
	}

	fmt.Println("✅ Store creation response:")
	fmt.Println("Message:", res.Message)
	fmt.Println("Store Name:", res.Data.StoreName)

	return nil
}
