package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
	"github.com/rodrigocavalhero/cep-gcr/internal/handler"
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

func TestWeatherHandler_GetWeatherByZipcode(t *testing.T) {
	buildHandler := func(locationProvider mockLocationProvider, weatherProvider mockWeatherProvider) http.HandlerFunc {
		svc := service.NewWeatherService(locationProvider, weatherProvider)
		h := handler.NewWeatherHandler(svc)
		return h.GetWeatherByZipcode
	}

	t.Run("success", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/weather/01310100", nil)
		req.SetPathValue("zipcode", "01310100")
		rec := httptest.NewRecorder()

		buildHandler(
			mockLocationProvider{location: "São Paulo"},
			mockWeatherProvider{celsius: 28.5},
		)(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}

		var got domain.Temperature
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode response: %v", err)
		}

		want := domain.NewTemperature(28.5)
		if got != want {
			t.Fatalf("response = %+v, want %+v", got, want)
		}
	})

	t.Run("invalid zipcode", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/weather/123", nil)
		req.SetPathValue("zipcode", "123")
		rec := httptest.NewRecorder()

		buildHandler(mockLocationProvider{}, mockWeatherProvider{})(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
		}

		assertMessage(t, rec, "invalid zipcode")
	})

	t.Run("zipcode not found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/weather/99999999", nil)
		req.SetPathValue("zipcode", "99999999")
		rec := httptest.NewRecorder()

		buildHandler(
			mockLocationProvider{err: domain.ErrZipcodeNotFound},
			mockWeatherProvider{},
		)(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}

		assertMessage(t, rec, "can not find zipcode")
	})

	t.Run("internal error", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/weather/01310100", nil)
		req.SetPathValue("zipcode", "01310100")
		rec := httptest.NewRecorder()

		buildHandler(
			mockLocationProvider{location: "São Paulo"},
			mockWeatherProvider{err: errors.New("weather unavailable")},
		)(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}

		assertMessage(t, rec, "internal server error")
	})
}

func assertMessage(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	var payload struct {
		Message string `json:"message"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Message != want {
		t.Fatalf("message = %q, want %q", payload.Message, want)
	}
}
