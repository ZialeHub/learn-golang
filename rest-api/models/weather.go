package models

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

type GeocodeResults struct {
	Results []Geocode
}

type Geocode struct {
	ID        uint
	Name      string
	Latitude  float64
	Longitude float64
}
