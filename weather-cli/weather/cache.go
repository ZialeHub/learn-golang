package weather

import "time"

type WeatherCacheEntry struct {
	Weather    Weather
	LastUpdate time.Time
}

var weatherCache map[uint]WeatherCacheEntry = make(map[uint]WeatherCacheEntry)

func CityLastUpdate(cityCode uint) time.Time {
	return weatherCache[cityCode].LastUpdate
}
