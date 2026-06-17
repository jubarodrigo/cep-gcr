package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
	"github.com/rodrigocavalhero/cep-gcr/internal/handler"
	"github.com/rodrigocavalhero/cep-gcr/internal/server"
	"github.com/rodrigocavalhero/cep-gcr/internal/service"
)

type mockLocationProvider struct {
	location string
	err      error
}

func (m mockLocationProvider) GetLocation(_ context.Context, _ string) (string, error) {
	return m.location, m.err
}

type mockWeatherProvider struct {
	celsius float64
	err     error
}

func (m mockWeatherProvider) GetTemperatureCelsius(_ context.Context, _ string) (float64, error) {
	return m.celsius, m.err
}

func TestRouterIntegration(t *testing.T) {
	svc := service.NewWeatherService(
		mockLocationProvider{location: "São Paulo"},
		mockWeatherProvider{celsius: 28.5},
	)
	app := server.NewRouter(handler.NewWeatherHandler(svc))
	ts := httptest.NewServer(app)
	t.Cleanup(ts.Close)

	t.Run("root", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
	})

	t.Run("health", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/health")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
	})

	t.Run("weather success", func(t *testing.T) {
		resp, err := http.Get(ts.URL + "/weather/01310100")
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}

		var got domain.Temperature
		if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}

		want := domain.NewTemperature(28.5)
		if got != want {
			t.Fatalf("response = %+v, want %+v", got, want)
		}
	})
}
