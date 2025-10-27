package main

import (
	"log"
	"net/http"
	"os"

	"github.com/fullcycle/go-weather-service/internal/handlers"
	"github.com/fullcycle/go-weather-service/internal/services"
)

func main() {
	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY environment variable is required")
	}

	weatherService := services.NewWeatherService(weatherAPIKey)
	weatherHandler := handlers.NewWeatherHandler(weatherService)

	http.HandleFunc("/weather", weatherHandler.HandleWeatherRequest)
	
	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := "0.0.0.0:" + port
	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

