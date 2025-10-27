package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/fullcycle/go-weather-service/internal/services"
)

// Test validation errors that don't require API calls
func TestHandleWeatherRequest_Validation(t *testing.T) {
	// Use a dummy API key for validation tests
	weatherService := services.NewWeatherService("test-key")
	weatherHandler := NewWeatherHandler(weatherService)

	tests := []struct {
		name           string
		cep            string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "invalid CEP format - too short",
			cep:            "01310",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "invalid CEP format - too long",
			cep:            "013101000",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
		{
			name:           "missing CEP",
			cep:            "",
			expectedStatus: http.StatusUnprocessableEntity,
			expectedBody:   "invalid zipcode",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/weather?cep="+tt.cep, nil)
			w := httptest.NewRecorder()

			weatherHandler.HandleWeatherRequest(w, req)

			res := w.Result()
			if res.StatusCode != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, res.StatusCode)
			}

			if tt.expectedBody != "" {
				body, err := io.ReadAll(res.Body)
				if err != nil {
					t.Errorf("Failed to read body: %v", err)
					return
				}
				bodyStr := strings.TrimSpace(string(body))
				if bodyStr != tt.expectedBody {
					t.Errorf("Expected body %q, got %q", tt.expectedBody, bodyStr)
				}
			}
		})
	}
}

// Test full integration that requires API key
func TestHandleWeatherRequest_Integration(t *testing.T) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		t.Skip("WEATHER_API_KEY not set, skipping integration tests")
	}

	weatherService := services.NewWeatherService(apiKey)
	weatherHandler := NewWeatherHandler(weatherService)

	t.Run("valid CEP", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/weather?cep=01310100", nil)
		w := httptest.NewRecorder()

		weatherHandler.HandleWeatherRequest(w, req)

		res := w.Result()
		if res.StatusCode != http.StatusOK {
			t.Errorf("Expected status %d, got %d", http.StatusOK, res.StatusCode)
			return
		}

		var response map[string]float64
		if err := json.NewDecoder(res.Body).Decode(&response); err != nil {
			t.Errorf("Failed to decode response: %v", err)
			return
		}

		if response["temp_C"] == 0 && response["temp_F"] == 0 && response["temp_K"] == 0 {
			t.Error("Expected non-zero temperature values")
		}

		t.Logf("Response: temp_C=%.2f, temp_F=%.2f, temp_K=%.2f",
			response["temp_C"], response["temp_F"], response["temp_K"])
	})

	t.Run("invalid CEP - not found", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/weather?cep=00000000", nil)
		w := httptest.NewRecorder()

		weatherHandler.HandleWeatherRequest(w, req)

		res := w.Result()
		if res.StatusCode != http.StatusNotFound {
			t.Errorf("Expected status %d, got %d", http.StatusNotFound, res.StatusCode)
		}

		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Errorf("Failed to read body: %v", err)
			return
		}
		bodyStr := strings.TrimSpace(string(body))
		expectedBody := "can not find zipcode"
		if bodyStr != expectedBody {
			t.Errorf("Expected body %q, got %q", expectedBody, bodyStr)
		}
	})
}

func TestHandleWeatherRequestMethodNotAllowed(t *testing.T) {
	// Use a dummy API key for method validation test
	weatherService := services.NewWeatherService("test-key")
	weatherHandler := NewWeatherHandler(weatherService)

	req := httptest.NewRequest("POST", "/weather?cep=01310100", nil)
	w := httptest.NewRecorder()

	weatherHandler.HandleWeatherRequest(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %d, got %d", http.StatusMethodNotAllowed, res.StatusCode)
	}
}

