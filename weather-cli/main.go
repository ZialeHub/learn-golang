package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"ziale/weather-cli/weather"

	"github.com/fatih/color"
	"golang.org/x/term"
)

const DisplayMenuLineCount uint = 1

func main() {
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
	oldTerm, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldTerm)

	reader := bufio.NewReader(os.Stdin)

	var lastUpdate time.Time
	fetchAndDisplayWeather := func() {
		w, err := weather.GetWeather(cityName, unit)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		weather.DisplayWeather(cityName, *w, unit)
		lastUpdate = weather.CityLastUpdate(w.CityId)
		fmt.Print(strings.Join([]string{color.GreenString("[r]"), "refresh", color.RedString("[q]"), "quit", color.YellowString("last update:"), lastUpdate.Format(time.TimeOnly)}, " ") + "\r\n")
	}
	fetchAndDisplayWeather()
	for {
		b, err := reader.ReadByte()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		switch b {
		case 'r':
			clearWeatherDisplay()
			fetchAndDisplayWeather()
			continue
		case 'q', 3:
			clearLastRow()
			fmt.Print("Goodbye!\r\n")
			return
		}
	}
}

func clearWeatherDisplay() {
	fmt.Printf("\033[%dA", weather.DisplayLineCount+DisplayMenuLineCount)
	fmt.Print("\033[J")
}

func clearLastRow() {
	fmt.Printf("\033[%dA", DisplayMenuLineCount)
	fmt.Print("\033[J")
}
