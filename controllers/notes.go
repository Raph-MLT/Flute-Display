package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"flut-display/helpers"
	"flut-display/models"
	"flut-display/services"
)

func NouvelleNote(w http.ResponseWriter, r *http.Request) {
	helpers.Render(w, http.StatusOK, "note-form.html", models.PageNote{DureeJours: 5})
}

func CreerNote(w http.ResponseWriter, r *http.Request) {
	page, ok := lireFormulaireNote(w, r)
	if !ok {
		return
	}
	if page.Erreur != "" {
		helpers.Render(w, http.StatusBadRequest, "note-form.html", page)
		return
	}
	if err := services.CreerNote(page.Texte, page.Signature, page.DureeJours); err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func FormulaireModifierNote(w http.ResponseWriter, r *http.Request) {
	note, err := services.TrouverNote(r.PathValue("id"))
	if errors.Is(err, services.ErrNoteIntrouvable) {
		NotFound(w, r)
		return
	}
	if err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	page := models.PageNote{
		ID:         note.ID,
		Texte:      note.Texte,
		Signature:  note.Signature,
		DureeJours: services.DureeProposee(note, time.Now()),
	}
	helpers.Render(w, http.StatusOK, "note-form.html", page)
}

func ModifierNote(w http.ResponseWriter, r *http.Request) {
	page, ok := lireFormulaireNote(w, r)
	if !ok {
		return
	}
	page.ID = r.PathValue("id")
	if page.Erreur != "" {
		helpers.Render(w, http.StatusBadRequest, "note-form.html", page)
		return
	}
	err := services.ModifierNote(page.ID, page.Texte, page.Signature, page.DureeJours)
	if errors.Is(err, services.ErrNoteIntrouvable) {
		NotFound(w, r)
		return
	}
	if err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func SupprimerNote(w http.ResponseWriter, r *http.Request) {
	if err := services.SupprimerNote(r.PathValue("id")); err != nil {
		log.Println(err)
		ErreurServeur(w, r)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// lireFormulaireNote lit et valide les champs. Renvoie false si la page d'erreur a déjà été envoyée.
func lireFormulaireNote(w http.ResponseWriter, r *http.Request) (models.PageNote, bool) {
	if !helpers.LireFormulaire(w, r) {
		return models.PageNote{}, false
	}
	duree, err := strconv.Atoi(r.FormValue("duree"))
	if err != nil {
		duree = -1 // refusé par la validation
	}
	page := models.PageNote{
		// Le navigateur envoie les retours à la ligne en "\r\n" : on garde "\n" pour compter juste.
		Texte:      strings.ReplaceAll(strings.TrimSpace(r.FormValue("texte")), "\r\n", "\n"),
		Signature:  strings.TrimSpace(r.FormValue("signature")),
		DureeJours: duree,
	}
	page.Erreur = services.ValiderNote(page.Texte, page.Signature, page.DureeJours)
	return page, true
}
