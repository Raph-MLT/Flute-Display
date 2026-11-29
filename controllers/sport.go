package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"flut-display/helpers"
	"flut-display/models"
	"flut-display/services"
	"flut-display/storage"
)

// ----- Pages -----

func SportColocs(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if echec(w, r, err) {
		return
	}
	helpers.Render(w, http.StatusOK, "sport-colocs.html", reglages.Colocs)
}

func SportColoc(w http.ResponseWriter, r *http.Request) {
	if page, ok := pageColoc(w, r); ok {
		helpers.Render(w, http.StatusOK, "sport-coloc.html", page)
	}
}

func Categorie(w http.ResponseWriter, r *http.Request) {
	if page, ok := pageCategorie(w, r); ok {
		helpers.Render(w, http.StatusOK, "sport-categorie.html", page)
	}
}

func Programme(w http.ResponseWriter, r *http.Request) {
	if page, ok := pageProgramme(w, r); ok {
		helpers.Render(w, http.StatusOK, "sport-programme.html", page)
	}
}

func NouveauProgramme(w http.ResponseWriter, r *http.Request) {
	page, ok := pageCategorie(w, r)
	if !ok {
		return
	}
	page.Programme = models.Programme{Repos: 90, Exercices: []models.Exercice{page.ExerciceVide()}}
	helpers.Render(w, http.StatusOK, "sport-programme-form.html", page)
}

func FormulaireModifierProgramme(w http.ResponseWriter, r *http.Request) {
	if page, ok := pageProgramme(w, r); ok {
		helpers.Render(w, http.StatusOK, "sport-programme-form.html", page)
	}
}

func Seance(w http.ResponseWriter, r *http.Request) {
	page, ok := pageProgramme(w, r)
	if !ok {
		return
	}
	reglages, err := storage.Settings.Lire()
	if echec(w, r, err) {
		return
	}
	page.PasSecondes = reglages.Timer.PasSecondes
	helpers.Render(w, http.StatusOK, "sport-seance.html", page)
}

func Historique(w http.ResponseWriter, r *http.Request) {
	page, ok := pageColoc(w, r)
	if !ok {
		return
	}
	seances, err := services.SeancesDuColoc(page.Coloc.ID)
	if echec(w, r, err) {
		return
	}
	page.Seances = seances
	helpers.Render(w, http.StatusOK, "sport-historique.html", page)
}

// ----- Actions (POST) -----

func SupprimerSeance(w http.ResponseWriter, r *http.Request) {
	colocID := r.PathValue("colocId")
	if echec(w, r, services.SupprimerSeance(colocID, r.PathValue("id"))) {
		return
	}
	http.Redirect(w, r, "/sport/"+colocID+"/historique", http.StatusSeeOther)
}

func ModifierTemps(w http.ResponseWriter, r *http.Request) {
	page, ok := pageColoc(w, r)
	if !ok || !helpers.LireFormulaire(w, r) {
		return
	}
	err := services.ModifierTemps(page.Coloc.ID, r.FormValue("temps"))
	if refuse(w, err, "sport-coloc.html", &page) || echec(w, r, err) {
		return
	}
	http.Redirect(w, r, "/sport/"+page.Coloc.ID, http.StatusSeeOther)
}

func CreerCategorie(w http.ResponseWriter, r *http.Request) {
	page, ok := pageColoc(w, r)
	if !ok || !helpers.LireFormulaire(w, r) {
		return
	}
	err := services.CreerCategorie(page.Coloc.ID, r.FormValue("nom"))
	if refuse(w, err, "sport-coloc.html", &page) || echec(w, r, err) {
		return
	}
	http.Redirect(w, r, "/sport/"+page.Coloc.ID, http.StatusSeeOther)
}

func RenommerCategorie(w http.ResponseWriter, r *http.Request) {
	page, ok := pageCategorie(w, r)
	if !ok || !helpers.LireFormulaire(w, r) {
		return
	}
	err := services.RenommerCategorie(page.Coloc.ID, page.Categorie.ID, r.FormValue("nom"))
	if refuse(w, err, "sport-categorie.html", &page) || echec(w, r, err) {
		return
	}
	http.Redirect(w, r, urlCategorie(page), http.StatusSeeOther)
}

func SupprimerCategorie(w http.ResponseWriter, r *http.Request) {
	colocID := r.PathValue("colocId")
	if echec(w, r, services.SupprimerCategorie(colocID, r.PathValue("catId"))) {
		return
	}
	http.Redirect(w, r, "/sport/"+colocID, http.StatusSeeOther)
}

func CreerProgramme(w http.ResponseWriter, r *http.Request) {
	page, ok := pageCategorie(w, r)
	if !ok || !helpers.LireFormulaire(w, r) {
		return
	}
	page.Programme = lireProgramme(r)
	id, err := services.CreerProgramme(page.Coloc.ID, page.Categorie.ID, page.Programme)
	if refuse(w, err, "sport-programme-form.html", &page) || echec(w, r, err) {
		return
	}
	page.Programme.ID = id
	http.Redirect(w, r, urlProgramme(page), http.StatusSeeOther)
}

func ModifierProgramme(w http.ResponseWriter, r *http.Request) {
	page, ok := pageProgramme(w, r)
	if !ok || !helpers.LireFormulaire(w, r) {
		return
	}
	modifie := lireProgramme(r)
	modifie.ID = page.Programme.ID // le formulaire réaffiché reste en mode « modifier »
	page.Programme = modifie
	err := services.ModifierProgramme(page.Coloc.ID, modifie.ID, modifie)
	if refuse(w, err, "sport-programme-form.html", &page) || echec(w, r, err) {
		return
	}
	http.Redirect(w, r, urlProgramme(page), http.StatusSeeOther)
}

func SupprimerProgramme(w http.ResponseWriter, r *http.Request) {
	page, ok := pageProgramme(w, r)
	if !ok || echec(w, r, services.SupprimerProgramme(page.Coloc.ID, page.Programme.ID)) {
		return
	}
	http.Redirect(w, r, urlCategorie(page), http.StatusSeeOther)
}

// ----- Outils -----

// pageColoc charge le coloc de l'URL. Si ça échoue, la page 404/500 est déjà envoyée.
func pageColoc(w http.ResponseWriter, r *http.Request) (models.PageSport, bool) {
	coloc, donnees, err := services.DonneesColoc(r.PathValue("colocId"))
	if echec(w, r, err) {
		return models.PageSport{}, false
	}
	return models.PageSport{Coloc: coloc, Donnees: donnees}, true
}

func pageCategorie(w http.ResponseWriter, r *http.Request) (models.PageSport, bool) {
	page, ok := pageColoc(w, r)
	if !ok {
		return page, false
	}
	categorie, err := services.TrouverCategorie(page.Donnees, r.PathValue("catId"))
	if echec(w, r, err) {
		return page, false
	}
	page.Categorie = categorie
	return page, true
}

func pageProgramme(w http.ResponseWriter, r *http.Request) (models.PageSport, bool) {
	page, ok := pageColoc(w, r)
	if !ok {
		return page, false
	}
	categorie, programme, err := services.TrouverProgramme(page.Donnees, r.PathValue("progId"))
	if echec(w, r, err) {
		return page, false
	}
	page.Categorie, page.Programme = categorie, programme
	return page, true
}

// lireProgramme lit le formulaire : les exercices arrivent en exercices[0][nom], exercices[1][nom]...
// Un nombre illisible devient 0 et sera refusé par la validation.
func lireProgramme(r *http.Request) models.Programme {
	repos, _ := strconv.Atoi(r.FormValue("repos"))
	p := models.Programme{Nom: strings.TrimSpace(r.FormValue("nom")), Repos: repos}
	for i := 0; ; i++ {
		prefixe := fmt.Sprintf("exercices[%d]", i)
		if _, existe := r.PostForm[prefixe+"[nom]"]; !existe {
			break
		}
		series, _ := strconv.Atoi(r.FormValue(prefixe + "[series]"))
		reps, _ := strconv.Atoi(r.FormValue(prefixe + "[reps]"))
		p.Exercices = append(p.Exercices, models.Exercice{
			Nom:    strings.TrimSpace(r.FormValue(prefixe + "[nom]")),
			Series: series,
			Reps:   reps,
		})
	}
	return p
}

func urlCategorie(page models.PageSport) string {
	return "/sport/" + page.Coloc.ID + "/categories/" + page.Categorie.ID
}

func urlProgramme(page models.PageSport) string {
	return "/sport/" + page.Coloc.ID + "/programmes/" + page.Programme.ID
}
