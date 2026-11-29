package models

import "time"

// Forecast : réponse brute de l'API Open-Meteo.
type Forecast struct {
	Current Current `json:"current"`
	Daily   Daily   `json:"daily"`
}

type Current struct {
	Temperature float64 `json:"temperature_2m"`
	WeatherCode int     `json:"weather_code"`
	EstJour     int     `json:"is_day"` // 1 le jour, 0 la nuit (fond de l'accueil)
}

type Daily struct {
	Time           []string  `json:"time"`
	TemperatureMax []float64 `json:"temperature_2m_max"`
	TemperatureMin []float64 `json:"temperature_2m_min"`
	WeatherCode    []int     `json:"weather_code"`
}

type Day struct {
	Date time.Time
	Min  float64
	Max  float64
	Code int
}

// Meteo : ce qu'on affiche dans le bloc météo de l'accueil.
type Meteo struct {
	Lieu       string
	Actuel     Current
	Aujourdhui Day   // min / max du jour
	Jours      []Day // les 6 prochains jours
}
