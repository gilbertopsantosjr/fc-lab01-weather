package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
)

type WeatherService struct {
	apiKey string
}

func NewWeatherService(apiKey string) *WeatherService {
	return &WeatherService{
		apiKey: apiKey,
	}
}

func (s *WeatherService) ValidateCEP(cep string) error {
	// Remove any non-digit characters
	cepRegex := regexp.MustCompile(`\D`)
	cep = cepRegex.ReplaceAllString(cep, "")

	// Check if CEP has 8 digits
	if len(cep) != 8 {
		return fmt.Errorf("invalid zipcode")
	}

	return nil
}

func (s *WeatherService) GetLocationFromCEP(cep string) (string, error) {
	// Remove any non-digit characters
	cepRegex := regexp.MustCompile(`\D`)
	cep = cepRegex.ReplaceAllString(cep, "")

	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch CEP data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var viaCEPResponse struct {
		Erro     string `json:"erro"`
		Localidade string `json:"localidade"`
		UF        string `json:"uf"`
	}

	if err := json.Unmarshal(body, &viaCEPResponse); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if viaCEPResponse.Erro != "" || viaCEPResponse.Localidade == "" {
		return "", fmt.Errorf("can not find zipcode")
	}

	location := fmt.Sprintf("%s,%s,Brazil", viaCEPResponse.Localidade, viaCEPResponse.UF)
	return location, nil
}

func (s *WeatherService) GetTemperature(location string) (float64, error) {
	// URL encode the location parameter
	encodedLocation := url.QueryEscape(location)
	apiURL := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no", s.apiKey, encodedLocation)

	resp, err := http.Get(apiURL)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	// Check if we got an error response (non-200 status or HTML)
	if resp.StatusCode != http.StatusOK {
		// Try to parse as JSON error first
		var errorResponse struct {
			Error struct {
				Message string `json:"message"`
				Code    int    `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &errorResponse) == nil {
			return 0, fmt.Errorf("weather API error: %s (code: %d)", errorResponse.Error.Message, errorResponse.Error.Code)
		}
		// If not JSON, likely HTML error page
		return 0, fmt.Errorf("weather API returned status %d: %s", resp.StatusCode, string(body[:min(len(body), 100)]))
	}

	var weatherResponse struct {
		Current struct {
			TempC float64 `json:"temp_c"`
		} `json:"current"`
	}

	if err := json.Unmarshal(body, &weatherResponse); err != nil {
		// Check if response starts with HTML
		bodyStr := string(body)
		if len(bodyStr) > 5 && bodyStr[:5] == "<!DOC" {
			return 0, fmt.Errorf("weather API returned HTML instead of JSON (possibly invalid API key): %s", bodyStr[:min(len(bodyStr), 200)])
		}
		return 0, fmt.Errorf("failed to parse weather response: %w. Response: %s", err, bodyStr[:min(len(bodyStr), 200)])
	}

	return weatherResponse.Current.TempC, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *WeatherService) ConvertTemperature(celsius float64) (float64, float64) {
	fahrenheit := celsius*1.8 + 32
	kelvin := celsius + 273
	return fahrenheit, kelvin
}

