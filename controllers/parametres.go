package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/skip2/go-qrcode"

	"flut-display/helpers"
	"flut-display/models"
	"flut-display/services"
	"flut-display/storage"
)

func Parametres(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if echec(w, r, err) {
		return
	}
	helpers.Render(w, http.StatusOK, "parametres.html", pageParametres(reglages, nil))
}

// afficherErreur réaffiche la page avec le message dans la bonne section.
// reglages contient ce que l'utilisateur a tapé (pour ne pas lui faire tout retaper).
func afficherErreur(w http.ResponseWriter, section, message string, reglages models.Settings) {
	page := pageParametres(reglages, map[string]string{section: message})
	helpers.Render(w, http.StatusBadRequest, "parametres.html", page)
}

func pageParametres(reglages models.Settings, erreurs map[string]string) models.PageParametres {
	photos, err := services.ListerPhotos()
	if err != nil {
		log.Println("photos :", err) // la page s'affiche quand même, sans les miniatures
	}
	return models.PageParametres{Settings: reglages, Erreurs: erreurs, Photos: photos}
}

// enregistrer applique modif aux réglages et les sauvegarde.
// Erreur de saisie → page réaffichée avec le message ; sinon retour à la section.
func enregistrer(w http.ResponseWriter, r *http.Request, section string, modif func(*models.Settings) error) {
	err := storage.Settings.Modifier(modif)
	var saisie services.ErreurSaisie
	if errors.As(err, &saisie) {
		reglages, errLecture := storage.Settings.Lire()
		if echec(w, r, errLecture) {
			return
		}
		modif(&reglages) // recopie les valeurs tapées (refusées, donc non enregistrées)
		afficherErreur(w, section, saisie.Message, reglages)
		return
	}
	if echec(w, r, err) {
		return
	}
	http.Redirect(w, r, "/parametres#"+section, http.StatusSeeOther)
}

// ----- Colocs -----

func AjouterColoc(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	reponseColocs(w, r, services.AjouterColoc(r.FormValue("nom")))
}

func RenommerColoc(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	reponseColocs(w, r, services.RenommerColoc(r.PathValue("id"), r.FormValue("nom")))
}

func SupprimerColoc(w http.ResponseWriter, r *http.Request) {
	reponseColocs(w, r, services.SupprimerColoc(r.PathValue("id")))
}

func reponseColocs(w http.ResponseWriter, r *http.Request, err error) {
	var saisie services.ErreurSaisie
	if errors.As(err, &saisie) {
		reglages, errLecture := storage.Settings.Lire()
		if !echec(w, r, errLecture) {
			afficherErreur(w, "colocs", saisie.Message, reglages)
		}
		return
	}
	if echec(w, r, err) {
		return
	}
	http.Redirect(w, r, "/parametres#colocs", http.StatusSeeOther)
}

// ----- Affichage, Wi-Fi, timers, météo -----
// Un nombre illisible devient 0 (strconv.Atoi échoue) et sera refusé par la validation.

func ModifierAffichage(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	intervalle, _ := strconv.Atoi(r.FormValue("intervalle"))
	enregistrer(w, r, "affichage", func(s *models.Settings) error {
		return services.AppliquerAffichage(s, r.FormValue("affichage"), intervalle)
	})
}

func ModifierWifi(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	enregistrer(w, r, "wifi", func(s *models.Settings) error {
		return services.AppliquerWifi(s, r.FormValue("ssid"), r.FormValue("motDePasse"), r.FormValue("securite"))
	})
}

func ModifierTimers(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	nombre := func(champ string) int {
		n, _ := strconv.Atoi(r.FormValue(champ))
		return n
	}
	enregistrer(w, r, "timers", func(s *models.Settings) error {
		ancien := s.Pomodoro
		if err := services.AppliquerTimers(s, nombre("pas"), nombre("travail"), nombre("pause"), nombre("grandePause"), nombre("cycles")); err != nil {
			return err
		}
		return services.AjusterPomodoro(ancien, s.Pomodoro)
	})
}

func ModifierMeteo(w http.ResponseWriter, r *http.Request) {
	if !helpers.LireFormulaire(w, r) {
		return
	}
	enregistrer(w, r, "meteo", func(s *models.Settings) error {
		return services.AppliquerMeteo(s, r.FormValue("nomLieu"), r.FormValue("latitude"), r.FormValue("longitude"))
	})
}

// QRCodeWifi génère l'image du QR code Wi-Fi (404 si aucun réseau n'est configuré).
func QRCodeWifi(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if echec(w, r, err) {
		return
	}
	if reglages.Wifi.SSID == "" {
		NotFound(w, r)
		return
	}
	png, err := qrcode.Encode(services.TexteQRWifi(reglages.Wifi), qrcode.Medium, 512)
	if err != nil {
		log.Println("QR code :", err)
		ErreurServeur(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store") // l'image change quand on modifie le Wi-Fi
	w.Write(png)
}
