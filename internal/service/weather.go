package service

import (
	"context"

	"github.com/rodrigocavalhero/cep-gcr/internal/cep"
	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
	"github.com/rodrigocavalhero/cep-gcr/internal/weather"
)

type WeatherService struct {
	locationProvider cep.LocationProvider
	weatherProvider  weather.Provider
}

func NewWeatherService(locationProvider cep.LocationProvider, weatherProvider weather.Provider) *WeatherService {
	return &WeatherService{
		locationProvider: locationProvider,
		weatherProvider:  weatherProvider,
	}
}

func (s *WeatherService) GetWeatherByZipcode(ctx context.Context, rawZipcode string) (domain.Temperature, error) {
	zipcode, err := domain.NormalizeZipcode(rawZipcode)
	if err != nil {
		return domain.Temperature{}, err
	}

	location, err := s.locationProvider.GetLocation(ctx, zipcode)
	if err != nil {
		return domain.Temperature{}, err
	}

	celsius, err := s.weatherProvider.GetTemperatureCelsius(ctx, location)
	if err != nil {
		return domain.Temperature{}, err
	}

	return domain.NewTemperature(celsius), nil
}
