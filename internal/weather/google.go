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

type GoogleWeatherClient struct {
	apiKey           string
	weatherBaseURL   string
	geocodingBaseURL string
	httpClient       *http.Client
}

func NewGoogleWeatherClient(apiKey, weatherBaseURL, geocodingBaseURL string) *GoogleWeatherClient {
	if weatherBaseURL == "" {
		weatherBaseURL = "https://weather.googleapis.com/v1"
	}
	if geocodingBaseURL == "" {
		geocodingBaseURL = "https://maps.googleapis.com/maps/api"
	}

	return &GoogleWeatherClient{
		apiKey:           apiKey,
		weatherBaseURL:   weatherBaseURL,
		geocodingBaseURL: geocodingBaseURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

type geocodingResponse struct {
	Results []struct {
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
	Status string `json:"status"`
}

type currentConditionsResponse struct {
	Temperature struct {
		Degrees float64 `json:"degrees"`
		Unit    string  `json:"unit"`
	} `json:"temperature"`
}

func (c *GoogleWeatherClient) GetTemperatureCelsius(ctx context.Context, location string) (float64, error) {
	lat, lng, err := c.geocode(ctx, location)
	if err != nil {
		return 0, err
	}

	return c.getCurrentTemperature(ctx, lat, lng)
}

func (c *GoogleWeatherClient) geocode(ctx context.Context, location string) (float64, float64, error) {
	endpoint, err := url.Parse(c.geocodingBaseURL + "/geocode/json")
	if err != nil {
		return 0, 0, fmt.Errorf("parse geocoding url: %w", err)
	}

	query := endpoint.Query()
	query.Set("address", location)
	query.Set("key", c.apiKey)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return 0, 0, fmt.Errorf("create geocoding request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("call geocoding api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("geocoding api returned status %d", resp.StatusCode)
	}

	var payload geocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, 0, fmt.Errorf("decode geocoding response: %w", err)
	}

	if payload.Status != "OK" || len(payload.Results) == 0 {
		return 0, 0, fmt.Errorf("geocoding api status %s", payload.Status)
	}

	locationData := payload.Results[0].Geometry.Location
	return locationData.Lat, locationData.Lng, nil
}

func (c *GoogleWeatherClient) getCurrentTemperature(ctx context.Context, lat, lng float64) (float64, error) {
	endpoint, err := url.Parse(c.weatherBaseURL + "/currentConditions:lookup")
	if err != nil {
		return 0, fmt.Errorf("parse weather url: %w", err)
	}

	query := endpoint.Query()
	query.Set("key", c.apiKey)
	query.Set("location.latitude", fmt.Sprintf("%f", lat))
	query.Set("location.longitude", fmt.Sprintf("%f", lng))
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

	var payload currentConditionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("decode weather response: %w", err)
	}

	return payload.Temperature.Degrees, nil
}
