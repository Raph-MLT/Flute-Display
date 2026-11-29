package controllers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"flut-display/services"
)

// CreerSeance reçoit la séance terminée en JSON (POST /api/seances).
// Réponses : 201 {"id": ...} ou une erreur {"erreur": "message lisible"}.
func CreerSeance(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var recue services.SeanceRecue
	if err := json.NewDecoder(r.Body).Decode(&recue); err != nil {
		repondreJSON(w, http.StatusBadRequest, map[string]string{"erreur": "Données de séance illisibles."})
		return
	}

	id, err := services.EnregistrerSeance(recue, time.Now())
	var saisie services.ErreurSaisie
	switch {
	case err == nil:
		repondreJSON(w, http.StatusCreated, map[string]string{"id": id})
	case errors.As(err, &saisie):
		repondreJSON(w, http.StatusBadRequest, map[string]string{"erreur": saisie.Message})
	case errors.Is(err, services.ErrIntrouvable):
		repondreJSON(w, http.StatusNotFound, map[string]string{"erreur": "Coloc ou programme introuvable."})
	default:
		log.Println(err)
		repondreJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur du serveur."})
	}
}

// Pomodoro : GET /api/pomodoro renvoie l'état ; POST /api/pomodoro/{action} le modifie.
func Pomodoro(w http.ResponseWriter, r *http.Request) {
	repondrePomodoro(w, "")
}

func ActionPomodoro(w http.ResponseWriter, r *http.Request) {
	repondrePomodoro(w, r.PathValue("action"))
}

func repondrePomodoro(w http.ResponseWriter, action string) {
	etat, err := services.ActionPomodoro(action, time.Now())
	switch {
	case err == nil:
		repondreJSON(w, http.StatusOK, etat)
	case errors.Is(err, services.ErrIntrouvable):
		repondreJSON(w, http.StatusNotFound, map[string]string{"erreur": "Action inconnue."})
	default:
		log.Println(err)
		repondreJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur du serveur."})
	}
}

func repondreJSON(w http.ResponseWriter, status int, valeur any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(valeur)
}
