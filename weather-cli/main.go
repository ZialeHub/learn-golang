package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"ziale/weather-cli/weather"
)

func main() {
	fmt.Println("Weather CLI")
	flagCity := flag.String("city", "", "City name")
	flagUnit := flag.Uint("unit", 0, "Temperature unit: 0 (Celsius) or 1 (Fahrenheit)")
	flag.Parse()
	unit := weather.TempUnit(*flagUnit)
	if unit > 1 {
		fmt.Fprintln(os.Stderr, "temperature unit must be 0 (Celsius) or 1 (Fahrenheit)")
		os.Exit(1)
	}
	cityName := strings.TrimSpace(*flagCity)
	if len(cityName) == 0 {
		fmt.Fprintln(os.Stderr, "city name must not be empty")
		os.Exit(1)
	}
	w, err := weather.GetWeather(cityName)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	weather.DisplayWeather(*w, unit)
}
