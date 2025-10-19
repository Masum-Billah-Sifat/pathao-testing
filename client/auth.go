package client

import (
	"encoding/json"
	"pathao-testing/utils"
)

const baseURL = "https://courier-api-sandbox.pathao.com"

type TokenResponse struct {
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func IssueAccessToken() (*TokenResponse, error) {
	payload := map[string]string{
		"client_id":     "7N1aMJQbWm",
		"client_secret": "wRcaibZkUdSNz2EI9ZyuXLlNrnAv0TdPUPXMnD39",
		"grant_type":    "password",
		"username":      "test@pathao.com",
		"password":      "lovePathao",
	}

	url := baseURL + "/aladdin/api/v1/issue-token"
	resBody, err := utils.PostJSON(url, payload, nil)
	if err != nil {
		return nil, err
	}

	var token TokenResponse
	err = json.Unmarshal(resBody, &token)
	if err != nil {
		return nil, err
	}

	return &token, nil
}
