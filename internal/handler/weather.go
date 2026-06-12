package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/rodrigocavalhero/cep-gcr/internal/domain"
	"github.com/rodrigocavalhero/cep-gcr/internal/service"
)

type WeatherHandler struct {
	service *service.WeatherService
}

func NewWeatherHandler(service *service.WeatherService) *WeatherHandler {
	return &WeatherHandler{service: service}
}

type errorResponse struct {
	Message string `json:"message"`
}

func (h *WeatherHandler) GetWeatherByZipcode(w http.ResponseWriter, r *http.Request) {
	zipcode := r.PathValue("zipcode")

	temperature, err := h.service.GetWeatherByZipcode(r.Context(), zipcode)
	if err != nil {
		h.writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, temperature)
}

func (h *WeatherHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidZipcode):
		writeJSON(w, http.StatusUnprocessableEntity, errorResponse{Message: domain.ErrInvalidZipcode.Error()})
	case errors.Is(err, domain.ErrZipcodeNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{Message: domain.ErrZipcodeNotFound.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, errorResponse{Message: "internal server error"})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
