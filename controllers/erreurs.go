package controllers

import (
	"errors"
	"log"
	"net/http"

	"flut-display/helpers"
	"flut-display/models"
	"flut-display/services"
)

// echec envoie la page 404 (introuvable) ou 500 (autre problème) si err n'est pas nil.
// Renvoie true si une page d'erreur a été envoyée : le handler doit alors s'arrêter.
func echec(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, services.ErrIntrouvable) {
		NotFound(w, r)
	} else {
		log.Println(err)
		ErreurServeur(w, r)
	}
	return true
}

// refuse réaffiche la page avec le message si err est une erreur de saisie (code 400).
func refuse(w http.ResponseWriter, err error, template string, page *models.PageSport) bool {
	var saisie services.ErreurSaisie
	if !errors.As(err, &saisie) {
		return false
	}
	page.Erreur = saisie.Message
	helpers.Render(w, http.StatusBadRequest, template, page)
	return true
}

func NotFound(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusNotFound, "erreur.html", "Cette page n'existe pas.")
}

func ErreurServeur(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusInternalServerError, "erreur.html", "Une erreur est survenue. Réessaie dans un instant.")
}
