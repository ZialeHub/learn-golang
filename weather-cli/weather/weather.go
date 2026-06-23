package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/fatih/color"
)

type TempUnit int

const (
	Celsius TempUnit = iota
	Fahrenheit
)

type Location struct {
	Name           string
	Region         string
	Country        string
	TzId           string `json:"tz_id"`
	LocaltimeEpoch int64  `json:"localtime_epoch"`
	Localtime      string
}

type Condition struct {
	Text string
	Icon string
}

type CurrentWeather struct {
	LastUpdatedEpoch int     `json:"last_update_epoch"`
	LastUpdated      string  `json:"last_updated"`
	TempC            float64 `json:"temp_c"`
	TempF            float64 `json:"temp_f"`
	Condition        `json:"condition"`
	WindKph          float64 `json:"wind_kph"`
	WindDir          string  `json:"wind_dir"`
	PressureMb       float64 `json:"pressure_mb"`
	PrecipMm         float64 `json:"precip_mm"`
	Humidity         int64
}

type Weather struct {
	Location       `json:"location"`
	CurrentWeather `json:"current"`
}

type WeatherCacheEntry struct {
	weather    Weather
	lastUpdate time.Time
}

var weatherCache map[string]WeatherCacheEntry = make(map[string]WeatherCacheEntry)

func getAPIKey() string {
	return "YOURKEY"
}

func GetWeather(city string) (*Weather, error) {
	city = url.QueryEscape(city)
	if cachedWeather, ok := weatherCache[city]; ok {
		if time.Now().Unix()-cachedWeather.lastUpdate.Unix() < 600 { // 10 minute cache
			return &cachedWeather.weather, nil
		}
	}
	query := "?q=" + city + "&key=" + getAPIKey() + "&lang=en"
	resp, err := http.Get("https://api.weatherapi.com/v1/current.json" + query)
	if err != nil {
		return nil, err
	}
	fmt.Println(resp.Status)
	if resp.StatusCode != 200 {
		return nil, errors.New("unsuccessful request")
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var weatherResponse Weather
	if err := json.Unmarshal(data, &weatherResponse); err != nil {
		return nil, err
	}
	weatherCache[city] = WeatherCacheEntry{weather: weatherResponse, lastUpdate: time.Now()}
	return &weatherResponse, nil
}

func DisplayWeather(weather Weather, unit TempUnit) {
	values := []string{}
	values = append(values, strings.Join([]string{color.BlueString("%-10s", "Weather"), color.GreenString(weather.Condition.Text)}, ""))
	switch unit {
	case Celsius:
		values = append(values, strings.Join([]string{color.BlueString("%-10s", "Temp"), color.YellowString("%.1f°C", weather.TempC)}, ""))
	case Fahrenheit:
		values = append(values, strings.Join([]string{color.BlueString("%-10s", "Temp"), color.YellowString("%.1f°F", weather.TempF)}, ""))
	}
	values = append(values, strings.Join([]string{color.BlueString("%-10s", "Wind"), color.RedString("%.1fkm/h %s", weather.WindKph, weather.WindDir)}, ""))
	values = append(values, strings.Join([]string{color.BlueString("%-10s", "Humidity"), color.CyanString("%d%%", weather.Humidity)}, ""))
	values = append(values, strings.Join([]string{color.BlueString("%-10s", "Precip"), color.CyanString("%.1fmm", weather.PrecipMm)}, ""))
	values = append(values, strings.Join([]string{color.BlueString("%-10s", "Pressure"), color.MagentaString("%.1fmb", weather.PressureMb)}, ""))
	for _, value := range values {
		fmt.Println(value)
	}
}
