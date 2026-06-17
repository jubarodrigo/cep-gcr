package server

import (
	"encoding/json"
	"net/http"

	"github.com/rodrigocavalhero/cep-gcr/internal/handler"
)

func NewRouter(weatherHandler *handler.WeatherHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handleRoot)
	mux.HandleFunc("GET /weather/{zipcode}", weatherHandler.GetWeatherByZipcode)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func handleRoot(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"service": "cep-gcr",
		"message": "API de clima por CEP",
		"endpoints": map[string]string{
			"weather": "GET /weather/{cep}",
			"health":  "GET /health",
		},
		"example": "/weather/01310100",
	})
}
