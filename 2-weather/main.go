package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"text/tabwriter"
	"time"
)

const forecastURL = "https://api.openweathermap.org/data/2.5/forecast"

// OpenWeatherMap returns forecasts in three-hour intervals.
type forecastResponse struct {
	List []forecastItem `json:"list"`
	City struct {
		Timezone int `json:"timezone"`
	} `json:"city"`
}

type forecastItem struct {
	DT   int64 `json:"dt"`
	Main struct {
		Temp float64 `json:"temp"`
	} `json:"main"`
}

type dailyForecast struct {
	Date     time.Time
	Temp     float64
	Distance time.Duration
}

func getForecast(apiKey string) (*forecastResponse, error) {
	params := url.Values{}
	params.Set("lat", "-6.2088")
	params.Set("lon", "106.8456")
	params.Set("units", "metric")
	params.Set("appid", apiKey)

	req, err := http.NewRequest(http.MethodGet, forecastURL+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("could not get weather data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenWeatherMap returned status %s", resp.Status)
	}

	var data forecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("could not read weather response: %w", err)
	}
	if len(data.List) == 0 {
		return nil, errors.New("no forecast data received")
	}

	return &data, nil
}

func getDailyForecasts(items []forecastItem, timezoneOffset int) []dailyForecast {
	location := time.FixedZone("Jakarta", timezoneOffset)
	byDate := make(map[string]dailyForecast)

	for _, item := range items {
		forecastTime := time.Unix(item.DT, 0).In(location)
		dateKey := forecastTime.Format("2006-01-02")
		noon := time.Date(
			forecastTime.Year(), forecastTime.Month(), forecastTime.Day(),
			12, 0, 0, 0, location,
		)

		distance := forecastTime.Sub(noon)
		if distance < 0 {
			distance = -distance
		}

		current, exists := byDate[dateKey]
		if !exists || distance < current.Distance {
			byDate[dateKey] = dailyForecast{
				Date:     forecastTime,
				Temp:     item.Main.Temp,
				Distance: distance,
			}
		}
	}

	days := make([]dailyForecast, 0, len(byDate))
	for _, forecast := range byDate {
		days = append(days, forecast)
	}

	sort.Slice(days, func(i, j int) bool {
		return days[i].Date.Before(days[j].Date)
	})

	if len(days) > 5 {
		days = days[:5]
	}

	return days
}

func printForecast(days []dailyForecast) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "Weather\tForecast:")
	fmt.Fprintln(w, "-------\t---------")

	for _, day := range days {
		fmt.Fprintf(w, "%s\t%.2f°C\n", day.Date.Format("Mon, 02 Jan 2006"), day.Temp)
	}

	w.Flush()
}

func main() {
	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		fmt.Fprintln(os.Stderr, "Please set the OPENWEATHER_API_KEY environment variable.")
		os.Exit(1)
	}

	data, err := getForecast(apiKey)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	days := getDailyForecasts(data.List, data.City.Timezone)
	if len(days) < 5 {
		fmt.Fprintf(os.Stderr, "Expected 5 forecast days, but received %d.\n", len(days))
		os.Exit(1)
	}

	fmt.Println("Jakarta - 5 Day Weather Forecast")
	printForecast(days)
}
