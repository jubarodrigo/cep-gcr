package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Provider interface {
	GetTemperatureCelsius(ctx context.Context, location string) (float64, error)
}

type WeatherAPIClient struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewWeatherAPIClient(apiKey, baseURL string) *WeatherAPIClient {
	if baseURL == "" {
		baseURL = "https://api.weatherapi.com/v1"
	}

	return &WeatherAPIClient{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type weatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func (c *WeatherAPIClient) GetTemperatureCelsius(ctx context.Context, location string) (float64, error) {
	endpoint, err := url.Parse(fmt.Sprintf("%s/current.json", c.baseURL))
	if err != nil {
		return 0, fmt.Errorf("parse weather api url: %w", err)
	}

	query := endpoint.Query()
	query.Set("key", c.apiKey)
	query.Set("q", location)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, fmt.Errorf("create weather request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("call weather api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather api returned status %d", resp.StatusCode)
	}

	var payload weatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("decode weather response: %w", err)
	}

	return payload.Current.TempC, nil
}
