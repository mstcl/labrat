package immich

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const StatisticsPath = "/api/server/statistics"

type ImmichStats struct {
	TotalPhotos int `json:"photos"`
	TotalVideos int `json:"videos"`
	Usage       int `json:"usage"`
}

type ImmichConnection struct {
	ApiKey string
	Host   string
}

type ImmichError struct {
	Message    string `json:"message"`
	Error      string `json:"error"`
	StatusCode string `json:"statusCode"`
}

func (c *ImmichConnection) SendStatisticsRequest() (*ImmichStats, error) {
	requestUrl := fmt.Sprintf("%s%s", strings.TrimSuffix(c.Host, "/"), StatisticsPath)

	req, err := http.NewRequest("GET", requestUrl, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", c.ApiKey)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.Body != nil {
		defer resp.Body.Close()
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		var decodedBody ImmichError

		if err := json.Unmarshal(body, &decodedBody); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%d - %s %s", decodedBody.StatusCode, decodedBody.Error, decodedBody.Message)
	}

	var decodedBody ImmichStats

	if err := json.Unmarshal(body, &decodedBody); err != nil {
		return nil, err
	}

	return &decodedBody, nil
}
