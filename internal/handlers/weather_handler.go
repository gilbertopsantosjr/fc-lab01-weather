package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/fullcycle/go-weather-service/internal/services"
)

type WeatherHandler struct {
	weatherService *services.WeatherService
}

func NewWeatherHandler(weatherService *services.WeatherService) *WeatherHandler {
	return &WeatherHandler{
		weatherService: weatherService,
	}
}

func (h *WeatherHandler) HandleWeatherRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	cep := r.URL.Query().Get("cep")
	if cep == "" {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Validate CEP format
	if err := h.weatherService.ValidateCEP(cep); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	// Get location from CEP
	location, err := h.weatherService.GetLocationFromCEP(cep)
	if err != nil {
		if err.Error() == "can not find zipcode" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		log.Printf("Error getting location from CEP: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Get temperature
	celsius, err := h.weatherService.GetTemperature(location)
	if err != nil {
		log.Printf("Error getting temperature: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Convert temperatures
	fahrenheit, kelvin := h.weatherService.ConvertTemperature(celsius)

	// Prepare response
	response := map[string]float64{
		"temp_C": celsius,
		"temp_F": fahrenheit,
		"temp_K": kelvin,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

