package services

import (
	"os"
	"testing"
)

func TestValidateCEP(t *testing.T) {
	// No API key needed for validation tests
	service := NewWeatherService("test-key")

	tests := []struct {
		name    string
		cep     string
		wantErr bool
		errMsg  string
	}{
		{"valid CEP", "01310100", false, ""},
		{"valid CEP with dash", "01310-100", false, ""},
		{"valid CEP with spaces", "01310 100", false, ""},
		{"invalid CEP - too short", "0131010", true, "invalid zipcode"},
		{"invalid CEP - too long", "013101000", true, "invalid zipcode"},
		{"invalid CEP - letters", "01310ABC", true, "invalid zipcode"},
		{"empty CEP", "", true, "invalid zipcode"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateCEP(tt.cep)
			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.errMsg {
					t.Errorf("Expected error message %q, got %q", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestGetLocationFromCEP(t *testing.T) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		t.Skip("WEATHER_API_KEY not set, skipping test")
	}

	service := NewWeatherService(apiKey)

	// Test with a valid CEP (São Paulo - Av Paulista)
	location, err := service.GetLocationFromCEP("01310100")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if location == "" {
		t.Fatalf("Expected location, got empty string")
	}
	t.Logf("Location: %s", location)

	// Test with invalid CEP
	_, err = service.GetLocationFromCEP("00000000")
	if err == nil {
		t.Fatalf("Expected error for invalid CEP")
	}
	if err.Error() != "can not find zipcode" {
		t.Errorf("Expected 'can not find zipcode' error, got: %v", err)
	}
}

func TestGetTemperature(t *testing.T) {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		t.Skip("WEATHER_API_KEY not set, skipping test")
	}

	service := NewWeatherService(apiKey)

	// Get location first
	location, err := service.GetLocationFromCEP("01310100")
	if err != nil {
		t.Fatalf("Failed to get location: %v", err)
	}

	// Get temperature
	temp, err := service.GetTemperature(location)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if temp == 0 {
		t.Error("Expected non-zero temperature")
	}
	t.Logf("Temperature in Celsius: %.2f", temp)
}

func TestConvertTemperature(t *testing.T) {
	// No API key needed for temperature conversion
	service := NewWeatherService("test-key")

	celsius := 28.5
	fahrenheit, kelvin := service.ConvertTemperature(celsius)

	expectedF := celsius*1.8 + 32
	expectedK := celsius + 273

	if fahrenheit != expectedF {
		t.Errorf("Expected fahrenheit %.2f, got %.2f", expectedF, fahrenheit)
	}

	if kelvin != expectedK {
		t.Errorf("Expected kelvin %.2f, got %.2f", expectedK, kelvin)
	}

	t.Logf("Celsius: %.2f, Fahrenheit: %.2f, Kelvin: %.2f", celsius, fahrenheit, kelvin)
}

