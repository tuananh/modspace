package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type weatherPlace struct {
	Name     string  `json:"name"`
	Admin1   string  `json:"admin1,omitempty"`
	Country  string  `json:"country,omitempty"`
	Timezone string  `json:"timezone,omitempty"`
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
}

func (p weatherPlace) Label() string {
	parts := []string{p.Name}
	if p.Country != "" && !strings.EqualFold(p.Country, p.Name) {
		parts = append(parts, p.Country)
	}
	return strings.Join(parts, ", ")
}

func (p weatherPlace) ShortLabel() string {
	if p.Name != "" {
		return p.Name
	}
	return p.Label()
}

type weatherNow struct {
	Time     time.Time
	Temp     float64
	Feels    float64
	High     float64
	Low      float64
	Humidity float64
	Wind     float64
	Gusts    float64
	Pressure float64
	Cloud    float64
	UV       float64
	Code     int
	IsDay    bool
}

type weatherDay struct {
	Date   time.Time
	Code   int
	High   float64
	Low    float64
	Precip int
	UV     float64
}

type weatherHour struct {
	Time   time.Time
	Temp   float64
	Code   int
	Precip int
	Wind   float64
}

type weatherForecast struct {
	Place   weatherPlace  `json:"place"`
	Now     weatherNow    `json:"now"`
	Days    []weatherDay  `json:"days"`
	Hours   []weatherHour `json:"hours"`
	Fetched time.Time     `json:"fetched"`
}

func weatherHTTPClient() *http.Client {
	return &http.Client{Timeout: 10 * time.Second}
}

func weatherGet(ctx context.Context, raw string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "modspace/"+appVersion+" (weather)")
	resp, err := weatherHTTPClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("weather service returned %s", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("weather data: %w", err)
	}
	return nil
}

func geocodeWeather(ctx context.Context, query string) ([]weatherPlace, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, nil
	}
	u := "https://geocoding-api.open-meteo.com/v1/search?" + url.Values{
		"name":     {q},
		"count":    {"6"},
		"language": {"en"},
		"format":   {"json"},
	}.Encode()
	var payload struct {
		Results []struct {
			Name      string  `json:"name"`
			Admin1    string  `json:"admin1"`
			Country   string  `json:"country"`
			Timezone  string  `json:"timezone"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"results"`
	}
	if err := weatherGet(ctx, u, &payload); err != nil {
		return nil, err
	}
	out := make([]weatherPlace, 0, len(payload.Results))
	for _, r := range payload.Results {
		out = append(out, weatherPlace{
			Name: r.Name, Admin1: r.Admin1, Country: r.Country,
			Timezone: r.Timezone, Lat: r.Latitude, Lon: r.Longitude,
		})
	}
	return out, nil
}

func fetchWeather(ctx context.Context, place weatherPlace) (weatherForecast, error) {
	u := "https://api.open-meteo.com/v1/forecast?" + url.Values{
		"latitude":           {strconv.FormatFloat(place.Lat, 'f', 4, 64)},
		"longitude":          {strconv.FormatFloat(place.Lon, 'f', 4, 64)},
		"current":            {"temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,cloud_cover,pressure_msl,wind_speed_10m,wind_direction_10m,wind_gusts_10m"},
		"hourly":             {"temperature_2m,weather_code,precipitation_probability,wind_speed_10m"},
		"daily":              {"weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,uv_index_max"},
		"timezone":           {"auto"},
		"forecast_days":      {"7"},
		"temperature_unit":   {"celsius"},
		"wind_speed_unit":    {"kmh"},
		"precipitation_unit": {"mm"},
	}.Encode()
	var payload struct {
		Timezone string `json:"timezone"`
		Current  struct {
			Time        string  `json:"time"`
			Temperature float64 `json:"temperature_2m"`
			Humidity    float64 `json:"relative_humidity_2m"`
			Apparent    float64 `json:"apparent_temperature"`
			IsDay       int     `json:"is_day"`
			Code        int     `json:"weather_code"`
			Cloud       float64 `json:"cloud_cover"`
			Pressure    float64 `json:"pressure_msl"`
			Wind        float64 `json:"wind_speed_10m"`
			Gusts       float64 `json:"wind_gusts_10m"`
		} `json:"current"`
		Hourly struct {
			Time        []string  `json:"time"`
			Temperature []float64 `json:"temperature_2m"`
			Code        []int     `json:"weather_code"`
			Precip      []int     `json:"precipitation_probability"`
			Wind        []float64 `json:"wind_speed_10m"`
		} `json:"hourly"`
		Daily struct {
			Time   []string  `json:"time"`
			Code   []int     `json:"weather_code"`
			High   []float64 `json:"temperature_2m_max"`
			Low    []float64 `json:"temperature_2m_min"`
			Precip []int     `json:"precipitation_probability_max"`
			UV     []float64 `json:"uv_index_max"`
		} `json:"daily"`
	}
	if err := weatherGet(ctx, u, &payload); err != nil {
		return weatherForecast{}, err
	}
	if payload.Timezone != "" {
		place.Timezone = payload.Timezone
	}
	loc := time.Local
	if place.Timezone != "" {
		if loaded, err := time.LoadLocation(place.Timezone); err == nil {
			loc = loaded
		}
	}
	parse := func(value string) time.Time {
		for _, layout := range []string{"2006-01-02T15:04", "2006-01-02"} {
			if t, err := time.ParseInLocation(layout, value, loc); err == nil {
				return t
			}
		}
		return time.Time{}
	}
	f := weatherForecast{Place: place, Fetched: time.Now()}
	f.Now = weatherNow{
		Time: parse(payload.Current.Time), Temp: payload.Current.Temperature,
		Feels: payload.Current.Apparent, Humidity: payload.Current.Humidity,
		Wind: payload.Current.Wind, Gusts: payload.Current.Gusts,
		Pressure: payload.Current.Pressure, Cloud: payload.Current.Cloud,
		Code: payload.Current.Code, IsDay: payload.Current.IsDay == 1,
	}
	for i, day := range payload.Daily.Time {
		if i >= len(payload.Daily.Code) || i >= len(payload.Daily.High) || i >= len(payload.Daily.Low) {
			break
		}
		f.Days = append(f.Days, weatherDay{
			Date: parse(day), Code: payload.Daily.Code[i],
			High: payload.Daily.High[i], Low: payload.Daily.Low[i],
			Precip: weatherAtInt(payload.Daily.Precip, i), UV: weatherAtFloat(payload.Daily.UV, i),
		})
	}
	for i, hour := range payload.Hourly.Time {
		if i >= len(payload.Hourly.Temperature) || i >= len(payload.Hourly.Code) {
			break
		}
		f.Hours = append(f.Hours, weatherHour{
			Time: parse(hour), Temp: payload.Hourly.Temperature[i], Code: payload.Hourly.Code[i],
			Precip: weatherAtInt(payload.Hourly.Precip, i), Wind: weatherAtFloat(payload.Hourly.Wind, i),
		})
	}
	if len(f.Days) > 0 {
		f.Now.High = f.Days[0].High
		f.Now.Low = f.Days[0].Low
		f.Now.UV = f.Days[0].UV
	}
	return f, nil
}

func weatherAtInt(values []int, i int) int {
	if i >= 0 && i < len(values) {
		return values[i]
	}
	return 0
}

func weatherAtFloat(values []float64, i int) float64 {
	if i >= 0 && i < len(values) {
		return values[i]
	}
	return 0
}

type weatherCondition struct {
	Label string
	Emoji string
}

func weatherInfo(code int) weatherCondition {
	switch {
	case code == 0:
		return weatherCondition{"Clear", "☀️"}
	case code == 1:
		return weatherCondition{"Mainly Clear", "🌤️"}
	case code == 2:
		return weatherCondition{"Partly Cloudy", "⛅"}
	case code == 3:
		return weatherCondition{"Overcast", "☁️"}
	case code == 45 || code == 48:
		return weatherCondition{"Fog", "🌫️"}
	case code >= 51 && code <= 57:
		return weatherCondition{"Drizzle", "🌦️"}
	case code >= 61 && code <= 67:
		return weatherCondition{"Rain", "🌧️"}
	case code >= 71 && code <= 77:
		return weatherCondition{"Snow", "❄️"}
	case code >= 80 && code <= 82:
		return weatherCondition{"Showers", "🌦️"}
	case code >= 85 && code <= 86:
		return weatherCondition{"Snow Showers", "🌨️"}
	case code >= 95:
		return weatherCondition{"Thunderstorm", "⛈️"}
	default:
		return weatherCondition{"Unknown", "🌡️"}
	}
}

func weatherEmoji(code int) string { return weatherInfo(code).Emoji }
func weatherLabel(code int) string { return weatherInfo(code).Label }
