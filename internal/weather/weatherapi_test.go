package weather_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/weather"
)

func TestWeatherAPIClient_GetTemperatureCelsius(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "test-key" {
			t.Fatalf("unexpected api key: %q", r.URL.Query().Get("key"))
		}
		if r.URL.Query().Get("q") != "São Paulo" {
			t.Fatalf("unexpected location: %q", r.URL.Query().Get("q"))
		}

		_ = json.NewEncoder(w).Encode(map[string]any{
			"current": map[string]any{
				"temp_c": 28.5,
			},
		})
	}))
	t.Cleanup(server.Close)

	client := weather.NewWeatherAPIClient("test-key", server.URL)
	temp, err := client.GetTemperatureCelsius(context.Background(), "São Paulo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if temp != 28.5 {
		t.Fatalf("temperature = %v, want %v", temp, 28.5)
	}
}
