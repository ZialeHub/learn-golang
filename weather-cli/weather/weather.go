package weather

import (
	"context"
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

func (t TempUnit) String() string {
	switch t {
	case 0:
		return "celsius"
	case 1:
		return "fahrenheit"
	default:
		return ""
	}
}

func weatherCodeToDetails(weatherCode uint) string {
	switch weatherCode {
	case 0:
		return "Clear sky"
	case 1, 2, 3:
		return "Mainly clear, partly cloudy, and overcast"
	case 45, 48:
		return "Fog and depositing rime fog"
	case 51, 53, 55:
		return "Drizzle: Light, moderate, and dense intensity"
	case 56, 57:
		return "Freezing Drizzle: Light and dense intensity"
	case 61, 63, 65:
		return "Rain: Slight, moderate and heavy intensity"
	case 66, 67:
		return "Freezing Rain: Light and heavy intensity"
	case 71, 73, 75:
		return "Snow fall: Slight, moderate, and heavy intensity"
	case 77:
		return "Snow grains"
	case 80, 81, 82:
		return "Rain showers: Slight, moderate, and violent"
	case 85, 86:
		return "Snow showers slight and heavy"
	case 95:
		return "Thunderstorm: Slight or moderate"
	case 96, 99:
		return "Thunderstorm with slight and heavy hail"
	default:
		return "Unknown condition"
	}
}

type Weather struct {
	Current struct {
		Time          string
		Temperature   float64 `json:"temperature_2m"`
		Humidity      float64 `json:"relative_humidity_2m"`
		Precipitation float64
		WeatherCode   uint `json:"weather_code"`
	}
	Daily struct {
		Time                     []string
		WeatherCode              []uint    `json:"weather_code"`
		TemperatureMin           []float64 `json:"temperature_2m_min"`
		TemperatureMax           []float64 `json:"temperature_2m_max"`
		Sunset                   []string
		Sunrise                  []string
		WindSpeedMax             []float64 `json:"wind_speed_10m_max"`
		PrecipitationSum         []float64 `json:"precipitation_sum"`
		PrecipitationProbability []float64 `json:"precipitation_probability_max"`
	}
	CityId uint
}

type geocodeResults struct {
	Results []geocode
}

type geocode struct {
	ID        uint
	Name      string
	Latitude  float64
	Longitude float64
}

const DisplayLineCount uint = 10

func GetWeather(city string, unit TempUnit) (*Weather, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cityGeocode, err := getGeocodeCity(ctx, city)
	if err != nil {
		return nil, err
	}
	if cachedWeather, ok := weatherCache[cityGeocode.ID]; ok {
		if time.Now().Unix()-cachedWeather.LastUpdate.Unix() < 900 { // 15 minute cache
			return &cachedWeather.Weather, nil
		}
	}
	weatherRet, err := getForecast(ctx, cityGeocode, unit)
	if err != nil {
		return nil, err
	}
	weatherRet.CityId = cityGeocode.ID
	weatherCache[cityGeocode.ID] = WeatherCacheEntry{Weather: *weatherRet, LastUpdate: time.Now()}
	return weatherRet, nil
}

func DisplayWeather(cityName string, weather Weather, unit TempUnit) {
	today, err := time.Parse("2006-01-02T15:04", weather.Current.Time)
	if err == nil {
		rawTermPrintln(strings.Join([]string{fmt.Sprintf("%-15s", cityName), color.MagentaString("%s", today.Format("January 01 2006 15:04"))}, ""))
	} else {
		rawTermPrintln(cityName)
	}
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Weather"), color.GreenString(weatherCodeToDetails(weather.Current.WeatherCode))}, ""))
	sunrise, err := time.Parse("2006-01-02T15:04", weather.Daily.Sunrise[0])
	if err == nil {
		rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Sunrise"), color.MagentaString("%s", sunrise.Format("15:04"))}, ""))
	} else {
		rawTermPrintln("N/A")
	}
	sunset, err := time.Parse("2006-01-02T15:04", weather.Daily.Sunset[0])
	if err == nil {
		rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Sunset"), color.MagentaString("%s", sunset.Format("15:04"))}, ""))
	} else {
		rawTermPrintln("N/A")
	}
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Temp Min"), formatTemp(weather.Daily.TemperatureMin[0], unit)}, ""))
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Temp"), formatTemp(weather.Current.Temperature, unit)}, ""))
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Temp Max"), formatTemp(weather.Daily.TemperatureMax[0], unit)}, ""))
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Wind"), color.CyanString("%.1f kmh", weather.Daily.WindSpeedMax[0])}, ""))
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Humidity"), color.CyanString("%.1f%%", weather.Current.Humidity)}, ""))
	rawTermPrintln(strings.Join([]string{color.BlueString("%-15s", "Precip"), color.CyanString("%.1f%% | %.1fmm", weather.Daily.PrecipitationProbability[0], weather.Daily.PrecipitationSum[0])}, ""))
}

func formatTemp(value float64, unit TempUnit) string {
	switch unit {
	case Fahrenheit:
		return color.YellowString("%.1f°F", value)
	default:
		return color.YellowString("%.1f°C", value)
	}
}

func rawTermPrintln(s string) {
	fmt.Print(s + "\r\n")
}

func getGeocodeCity(ctx context.Context, city string) (*geocode, error) {
	city = url.QueryEscape(city)
	geocodeUrl := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=fr&format=json", city)
	geocodeRequest, err := http.NewRequestWithContext(ctx, "GET", geocodeUrl, nil)
	if err != nil {
		return nil, err
	}
	geocodeResponse, err := http.DefaultClient.Do(geocodeRequest)
	if err != nil {
		return nil, errors.New("bad request geocoding")
	}
	defer geocodeResponse.Body.Close()
	if geocodeResponse.StatusCode != 200 {
		return nil, errors.New("cannot find the city")
	}
	data, err := io.ReadAll(geocodeResponse.Body)
	if err != nil {
		return nil, err
	}
	var geocodeResults geocodeResults
	if err := json.Unmarshal(data, &geocodeResults); err != nil {
		return nil, err
	}
	if len(geocodeResults.Results) == 0 {
		return nil, errors.New("cannot find the city")
	}
	return &geocodeResults.Results[0], nil
}

func getForecast(ctx context.Context, cityGeocode *geocode, unit TempUnit) (*Weather, error) {
	weatherUrl := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&daily=weather_code,temperature_2m_min,temperature_2m_max,sunset,sunrise,wind_speed_10m_max,precipitation_sum,precipitation_probability_max&current=temperature_2m,relative_humidity_2m,precipitation,weather_code&timezone=Europe/London&forecast_days=1&temperature_unit=%s", cityGeocode.Latitude, cityGeocode.Longitude, unit)
	weatherRequest, err := http.NewRequestWithContext(ctx, "GET", weatherUrl, nil)
	if err != nil {
		return nil, err
	}
	weatherResponse, err := http.DefaultClient.Do(weatherRequest)
	if err != nil {
		return nil, err
	}
	defer weatherResponse.Body.Close()
	if weatherResponse.StatusCode != 200 {
		return nil, errors.New("unsuccessful request")
	}

	data, err := io.ReadAll(weatherResponse.Body)
	if err != nil {
		return nil, err
	}
	var weatherRet Weather
	if err := json.Unmarshal(data, &weatherRet); err != nil {
		return nil, err
	}
	return &weatherRet, nil
}
