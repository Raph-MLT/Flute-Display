package services

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"flut-display/api"
	"flut-display/models"
)

const dureeCacheMeteo = 15 * time.Minute

// Cache en mémoire : on n'appelle Open-Meteo qu'une fois toutes les 15 min.
// La clé contient le lieu et ses coordonnées : un changement dans les Paramètres est pris en compte tout de suite.
var cacheMeteo struct {
	sync.Mutex
	cle   string
	meteo models.Meteo
	date  time.Time
}

func GetMeteo(reglages models.MeteoReglages) (models.Meteo, error) {
	cacheMeteo.Lock()
	defer cacheMeteo.Unlock()

	cle := fmt.Sprintf("%s|%f,%f", reglages.NomLieu, reglages.Latitude, reglages.Longitude)
	if cacheMeteo.cle == cle && time.Since(cacheMeteo.date) < dureeCacheMeteo {
		return cacheMeteo.meteo, nil
	}

	forecast, err := api.GetForecast(reglages.Latitude, reglages.Longitude)
	if err != nil {
		return models.Meteo{}, err
	}
	jours, err := BuildDays(forecast.Daily)
	if err != nil {
		return models.Meteo{}, err
	}
	if len(jours) < 2 {
		return models.Meteo{}, errors.New("pas assez de jours dans la prévision")
	}

	meteo := models.Meteo{
		Lieu:       reglages.NomLieu,
		Actuel:     forecast.Current,
		Aujourdhui: jours[0],
		Jours:      jours[1:],
	}
	cacheMeteo.cle, cacheMeteo.meteo, cacheMeteo.date = cle, meteo, time.Now()
	return meteo, nil
}

func BuildDays(daily models.Daily) ([]models.Day, error) {
	n := len(daily.Time)
	if len(daily.TemperatureMin) != n || len(daily.TemperatureMax) != n || len(daily.WeatherCode) != n {
		return nil, errors.New("les tableaux de prévisions n'ont pas la même longueur")
	}

	var days []models.Day
	for i := 0; i < n; i++ {
		date, err := time.Parse("2006-01-02", daily.Time[i])
		if err != nil {
			return nil, err
		}
		day := models.Day{
			Date: date,
			Min:  daily.TemperatureMin[i],
			Max:  daily.TemperatureMax[i],
			Code: daily.WeatherCode[i],
		}
		days = append(days, day)
	}
	return days, nil
}
