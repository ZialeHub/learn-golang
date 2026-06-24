package weather

import "time"

type WeatherCacheEntry struct {
	Weather    Weather
	LastUpdate time.Time
}

var weatherCache map[uint]WeatherCacheEntry = make(map[uint]WeatherCacheEntry)

// 900 seconds == 15 minutes
const cacheSecondDuration int64 = 900

func CityLastUpdate(cityCode uint) time.Time {
	return weatherCache[cityCode].LastUpdate
}
