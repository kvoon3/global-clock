package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"global-clock/clock"
)

func (w *widget) startPixelWeatherFetch(st *pixelFaceState, zoneIdx int, key string, fahrenheit bool) {
	if zoneIdx < 0 || zoneIdx >= len(clock.Places) {
		return
	}
	place := clock.Places[zoneIdx]
	go func() {
		day, err := fetchPixelDay(place, fahrenheit)
		w.runOnMain(func() {
			st.finishFetch(key, day, err)
		})
	}()
}

func fetchPixelDay(place clock.Place, fahrenheit bool) (*pixelDay, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%.2f&longitude=%.2f&hourly=temperature_2m,weather_code&daily=sunrise,sunset&timezone=auto&forecast_days=1", place.Lat, place.Lon)
	if fahrenheit {
		url += "&temperature_unit=fahrenheit"
	}
	data, err := onlineGet(url)
	if err != nil {
		return nil, err
	}
	return parsePixelWeather(data, fahrenheit)
}

type pixelOpenMeteo struct {
	Hourly struct {
		Temperature2m []float64 `json:"temperature_2m"`
		WeatherCode   []int     `json:"weather_code"`
	} `json:"hourly"`
	Daily struct {
		Sunrise []string `json:"sunrise"`
		Sunset  []string `json:"sunset"`
	} `json:"daily"`
}

func parsePixelWeather(data []byte, fahrenheit bool) (*pixelDay, error) {
	var raw pixelOpenMeteo
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	n := len(raw.Hourly.Temperature2m)
	if len(raw.Hourly.WeatherCode) < n {
		n = len(raw.Hourly.WeatherCode)
	}
	if n > 24 {
		n = 24
	}
	if n == 0 {
		return nil, errors.New("pixel weather: empty forecast")
	}
	hours := make([]pixelHour, 0, n)
	for i := 0; i < n; i++ {
		cond, inten := pixelFromWeatherCode(raw.Hourly.WeatherCode[i])
		hours = append(hours, pixelHour{
			Temp:         raw.Hourly.Temperature2m[i],
			Condition:    cond,
			Intensity:    inten,
			IntensitySet: true,
		})
	}
	sunrise := ""
	if len(raw.Daily.Sunrise) > 0 {
		sunrise = raw.Daily.Sunrise[0]
	}
	sunset := ""
	if len(raw.Daily.Sunset) > 0 {
		sunset = raw.Daily.Sunset[0]
	}
	return createPixelDay(hours, sunrise, sunset, fahrenheit), nil
}

func pixelLoadingDay() *pixelDay {
	hours := make([]pixelHour, 24)
	for i := range hours {
		hours[i] = pixelHour{Temp: 0, Condition: pixelFog, Intensity: 0.9, IntensitySet: true}
	}
	return createPixelDay(hours, "", "", false)
}

func pixelSampleDay() *pixelDay {
	temps := []float64{4, 3, 3, 2, 2, 3, 5, 7, 9, 11, 13, 15, 17, 18, 19, 19, 18, 16, 14, 12, 10, 8, 6, 5}
	conds := []pixelCondition{
		pixelClear, pixelClear, pixelClear, pixelClear, pixelClear,
		pixelFog, pixelFog, pixelClear, pixelPartlyCloud, pixelPartlyCloud,
		pixelClear, pixelClear, pixelClear, pixelClear, pixelPartlyCloud,
		pixelRain, pixelRain, pixelRain, pixelCloudy, pixelClear,
		pixelClear, pixelClear, pixelClear, pixelClear,
	}
	intens := []float64{1, 1, 1, 1, 1, 0.6, 0.6, 1, 1, 1, 1, 1, 1, 1, 0.8, 0.55, 0.55, 0.8, 1, 1, 1, 1, 1, 1}
	hours := make([]pixelHour, 24)
	for i := range hours {
		hours[i] = pixelHour{Temp: temps[i], Condition: conds[i], Intensity: intens[i], IntensitySet: true}
	}
	return createPixelDay(hours, "6:12", "19:48", false)
}
