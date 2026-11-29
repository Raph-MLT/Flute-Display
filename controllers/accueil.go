package controllers

import (
	"log"
	"net/http"
	"time"

	"flut-display/helpers"
	"flut-display/models"
	"flut-display/services"
	"flut-display/storage"
)

func Accueil(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	page := models.PageAccueil{
		Maintenant: time.Now(),
		Meteo:      meteoOuNil(reglages.Meteo),
		Notes:      notesOuNil(),
		Wifi:       reglages.Wifi,
		Transports: services.BlocTransports(),
	}
	helpers.Render(w, http.StatusOK, "accueil.html", page)
}

// PartialNotes renvoie seulement le contenu du bloc post-it (rechargé par le JS toutes les 30 s).
func PartialNotes(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "bloc-notes", notesOuNil())
}

// PartialTransports renvoie seulement le bloc transports (rechargé par le JS toutes les 30 s).
func PartialTransports(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "bloc-transports", services.BlocTransports())
}

// notesOuNil renvoie nil si notes.json est illisible : le bloc affiche « indisponibles ».
func notesOuNil() *models.BlocNotes {
	bloc, err := services.NotesAccueil()
	if err != nil {
		log.Println("post-it indisponibles :", err)
		return nil
	}
	return &bloc
}

// PartialMeteo renvoie seulement le contenu du bloc météo (rechargé par le JS toutes les 10 min).
func PartialMeteo(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	helpers.Render(w, http.StatusOK, "bloc-meteo", meteoOuNil(reglages.Meteo))
}

// meteoOuNil renvoie nil si l'API est en panne : le template affiche alors « indisponible ».
func meteoOuNil(reglages models.MeteoReglages) *models.Meteo {
	meteo, err := services.GetMeteo(reglages)
	if err != nil {
		log.Println("météo indisponible :", err)
		return nil
	}
	return &meteo
}
