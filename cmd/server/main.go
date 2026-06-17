package main

import (
	"log"
	"net/http"
	"os"

	"github.com/rodrigocavalhero/cep-gcr/internal/cep"
	"github.com/rodrigocavalhero/cep-gcr/internal/handler"
	"github.com/rodrigocavalhero/cep-gcr/internal/server"
	"github.com/rodrigocavalhero/cep-gcr/internal/service"
	"github.com/rodrigocavalhero/cep-gcr/internal/weather"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	apiKey := os.Getenv("GOOGLE_MAPS_API_KEY")
	if apiKey == "" {
		log.Fatal("GOOGLE_MAPS_API_KEY environment variable is required")
	}

	viaCEPClient := cep.NewViaCEPClient(os.Getenv("VIACEP_BASE_URL"))
	weatherClient := weather.NewGoogleWeatherClient(
		apiKey,
		os.Getenv("GOOGLE_WEATHER_BASE_URL"),
		os.Getenv("GOOGLE_GEOCODING_BASE_URL"),
	)
	weatherService := service.NewWeatherService(viaCEPClient, weatherClient)
	weatherHandler := handler.NewWeatherHandler(weatherService)

	log.Printf("server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, server.NewRouter(weatherHandler)); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
