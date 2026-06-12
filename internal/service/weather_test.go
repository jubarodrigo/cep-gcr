package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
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

func TestWeatherService_GetWeatherByZipcode(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := service.NewWeatherService(
			mockLocationProvider{location: "São Paulo"},
			mockWeatherProvider{celsius: 28.5},
		)

		got, err := svc.GetWeatherByZipcode(context.Background(), "01310-100")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		want := domain.NewTemperature(28.5)
		if got != want {
			t.Fatalf("temperature = %+v, want %+v", got, want)
		}
	})

	t.Run("invalid zipcode", func(t *testing.T) {
		svc := service.NewWeatherService(mockLocationProvider{}, mockWeatherProvider{})
		_, err := svc.GetWeatherByZipcode(context.Background(), "123")
		if !errors.Is(err, domain.ErrInvalidZipcode) {
			t.Fatalf("error = %v, want %v", err, domain.ErrInvalidZipcode)
		}
	})

	t.Run("zipcode not found", func(t *testing.T) {
		svc := service.NewWeatherService(
			mockLocationProvider{err: domain.ErrZipcodeNotFound},
			mockWeatherProvider{},
		)
		_, err := svc.GetWeatherByZipcode(context.Background(), "99999999")
		if !errors.Is(err, domain.ErrZipcodeNotFound) {
			t.Fatalf("error = %v, want %v", err, domain.ErrZipcodeNotFound)
		}
	})
}
