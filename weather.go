package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// NWS API structures
type NWSPointsResponse struct {
	Properties struct {
		Forecast         string `json:"forecast"`
		RelativeLocation struct {
			Properties struct {
				City  string `json:"city"`
				State string `json:"state"`
			} `json:"properties"`
		} `json:"relativeLocation"`
	} `json:"properties"`
}

type NWSForecastResponse struct {
	Properties struct {
		Periods []struct {
			Name             string `json:"name"`
			Temperature      int    `json:"temperature"`
			TemperatureUnit  string `json:"temperatureUnit"`
			WindSpeed        string `json:"windSpeed"`
			WindDirection    string `json:"windDirection"`
			ShortForecast    string `json:"shortForecast"`
			DetailedForecast string `json:"detailedForecast"`
		} `json:"periods"`
	} `json:"properties"`
}

type WeatherFunction struct {
}

func NewWeatherFunction() *WeatherFunction {
	return &WeatherFunction{}
}

func (w *WeatherFunction) GetWeather(location string) (string, error) {
	// For demo purposes, we'll use some predefined coordinates for common locations
	// In a real app, you'd use a geocoding service
	coords := w.getCoordinatesForLocation(location)
	if coords == "" {
		return "", fmt.Errorf("location not supported in demo. Try: Jupiter FL, Miami FL, New York NY, Los Angeles CA, or Chicago IL")
	}

	// Get forecast URL from NWS points API
	pointsURL := fmt.Sprintf("https://api.weather.gov/points/%s", coords)

	resp, err := http.Get(pointsURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch weather points: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("weather service error (status %d)", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read points response: %w", err)
	}

	var points NWSPointsResponse
	if err := json.Unmarshal(body, &points); err != nil {
		return "", fmt.Errorf("failed to parse points data: %w", err)
	}

	// Get current forecast
	resp, err = http.Get(points.Properties.Forecast)
	if err != nil {
		return "", fmt.Errorf("failed to fetch forecast: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("forecast service error (status %d)", resp.StatusCode)
	}

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read forecast response: %w", err)
	}

	var forecast NWSForecastResponse
	if err := json.Unmarshal(body, &forecast); err != nil {
		return "", fmt.Errorf("failed to parse forecast data: %w", err)
	}

	if len(forecast.Properties.Periods) == 0 {
		return "", fmt.Errorf("no forecast data available")
	}

	// Get current period
	current := forecast.Properties.Periods[0]

	result := fmt.Sprintf("Weather for %s:\n", location)
	result += fmt.Sprintf("Period: %s\n", current.Name)
	result += fmt.Sprintf("Temperature: %d°%s\n", current.Temperature, current.TemperatureUnit)
	result += fmt.Sprintf("Conditions: %s\n", current.ShortForecast)
	result += fmt.Sprintf("Wind: %s %s\n", current.WindSpeed, current.WindDirection)
	result += fmt.Sprintf("Details: %s", current.DetailedForecast)

	return result, nil
}

// Simple coordinate mapping for demo purposes
func (w *WeatherFunction) getCoordinatesForLocation(location string) string {
	location = strings.ToLower(strings.TrimSpace(location))

	// Common locations with their lat,lon coordinates
	locations := map[string]string{
		"jupiter, fl":     "26.9342,-80.0942",
		"jupiter fl":      "26.9342,-80.0942",
		"miami, fl":       "25.7617,-80.1918",
		"miami fl":        "25.7617,-80.1918",
		"new york, ny":    "40.7128,-74.0060",
		"new york ny":     "40.7128,-74.0060",
		"los angeles, ca": "34.0522,-118.2437",
		"los angeles ca":  "34.0522,-118.2437",
		"chicago, il":     "41.8781,-87.6298",
		"chicago il":      "41.8781,-87.6298",
	}

	return locations[location]
}

func (w *WeatherFunction) GetFunctionDefinition() map[string]interface{} {
	return map[string]interface{}{
		"name":        "get_weather",
		"description": "Get the current weather for a specific US location using National Weather Service",
		"parameters": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"location": map[string]interface{}{
					"type":        "string",
					"description": "The city and state, e.g. 'Jupiter, FL' or 'New York, NY' (US locations only)",
				},
			},
			"required": []string{"location"},
		},
	}
}