package weather_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/weather"
)

func TestGoogleWeatherClient_GetTemperatureCelsius(t *testing.T) {
	geocodingServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("unexpected api key: %q", r.URL.Query().Get("key"))
		}
		if r.URL.Query().Get("address") != "São Paulo, SP, Brazil" {
			t.Fatalf("unexpected address: %q", r.URL.Query().Get("address"))
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"status": "OK",
			"results": []map[string]any{
				{
					"geometry": map[string]any{
						"location": map[string]any{
							"lat": -23.5505,
							"lng": -46.6333,
						},
					},
				},
			},
		})
	}))
	t.Cleanup(geocodingServer.Close)

	weatherServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("unexpected api key: %q", r.URL.Query().Get("key"))
		}
		if r.URL.Query().Get("location.latitude") == "" || r.URL.Query().Get("location.longitude") == "" {
			t.Fatalf("missing coordinates in request")
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"temperature": map[string]any{
				"degrees": 28.5,
				"unit":    "CELSIUS",
			},
		})
	}))
	t.Cleanup(weatherServer.Close)

	client := weather.NewGoogleWeatherClient("test-key", weatherServer.URL, geocodingServer.URL)
	temp, err := client.GetTemperatureCelsius(context.Background(), "São Paulo, SP, Brazil")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if temp != 28.5 {
		t.Fatalf("temperature = %v, want %v", temp, 28.5)
	}
}
