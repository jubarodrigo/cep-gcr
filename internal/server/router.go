package server

import (
	"net/http"

	"github.com/rodrigocavalhero/cep-gcr/internal/handler"
)

func NewRouter(weatherHandler *handler.WeatherHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /weather/{zipcode}", weatherHandler.GetWeatherByZipcode)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}
