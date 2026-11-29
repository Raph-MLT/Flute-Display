package services

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"flut-display/models"
)

// Les fonctions Appliquer… recopient d'abord les valeurs tapées dans les réglages, PUIS vérifient.
// En cas d'erreur, rien n'est enregistré (storage.Modifier n'écrit pas), mais le contrôleur peut
// rappeler la fonction sur une copie pour réafficher le formulaire avec ce que l'utilisateur a tapé.

func AppliquerAffichage(s *models.Settings, affichage string, intervalle int) error {
	s.Affichage = affichage
	s.DiaporamaIntervalleSec = intervalle
	switch {
	case affichage != "infos" && affichage != "diaporama":
		return ErreurSaisie{"Choix d'affichage invalide."}
	case intervalle < 3 || intervalle > 60:
		return ErreurSaisie{"La durée par photo doit être entre 3 et 60 secondes."}
	}
	return nil
}

// AppliquerWifi : un SSID vide désactive le QR code.
func AppliquerWifi(s *models.Settings, ssid, motDePasse, securite string) error {
	if securite == "nopass" {
		motDePasse = ""
	}
	s.Wifi = models.Wifi{SSID: ssid, MotDePasse: motDePasse, Securite: securite}
	switch {
	case securite != "WPA" && securite != "WEP" && securite != "nopass":
		return ErreurSaisie{"Type de sécurité invalide."}
	case len(ssid) > 32: // la norme Wi-Fi compte en octets
		return ErreurSaisie{"Le nom du réseau est trop long (32 caractères maximum)."}
	case ssid == "":
		return nil
	case securite == "WPA" && (len(motDePasse) < 8 || len(motDePasse) > 63):
		return ErreurSaisie{"Un mot de passe WPA fait entre 8 et 63 caractères."}
	case securite == "WEP" && (motDePasse == "" || len(motDePasse) > 26):
		return ErreurSaisie{"Mot de passe WEP invalide."}
	}
	return nil
}

func AppliquerTimers(s *models.Settings, pas, travail, pause, grandePause, cycles int) error {
	s.Timer.PasSecondes = pas
	s.Pomodoro = models.PomodoroReglages{
		TravailMin: travail, PauseMin: pause, GrandePauseMin: grandePause, CyclesAvantGrandePause: cycles,
	}
	switch {
	case !slices.Contains([]int{5, 10, 15, 30}, pas):
		return ErreurSaisie{"Le pas des boutons +/− doit être 5, 10, 15 ou 30 secondes."}
	case travail < 1 || travail > 120:
		return ErreurSaisie{"La durée de travail doit être entre 1 et 120 minutes."}
	case pause < 1 || pause > 60:
		return ErreurSaisie{"La durée de pause doit être entre 1 et 60 minutes."}
	case grandePause < 1 || grandePause > 120:
		return ErreurSaisie{"La durée de grande pause doit être entre 1 et 120 minutes."}
	case cycles < 1 || cycles > 10:
		return ErreurSaisie{"Le nombre de cycles avant la grande pause doit être entre 1 et 10."}
	}
	return nil
}

// AppliquerMeteo accepte « 43,304 » comme « 43.304 » (virgule à la française).
func AppliquerMeteo(s *models.Settings, nom, latitude, longitude string) error {
	nom = strings.TrimSpace(nom)
	lat, errLat := strconv.ParseFloat(strings.Replace(strings.TrimSpace(latitude), ",", ".", 1), 64)
	lon, errLon := strconv.ParseFloat(strings.Replace(strings.TrimSpace(longitude), ",", ".", 1), 64)
	s.Meteo = models.MeteoReglages{NomLieu: nom, Latitude: lat, Longitude: lon}
	switch {
	case nom == "" || utf8.RuneCountInString(nom) > 50:
		return ErreurSaisie{"Le nom du lieu est obligatoire (50 caractères maximum)."}
	case errLat != nil || lat < -90 || lat > 90:
		return ErreurSaisie{"La latitude doit être un nombre entre -90 et 90."}
	case errLon != nil || lon < -180 || lon > 180:
		return ErreurSaisie{"La longitude doit être un nombre entre -180 et 180."}
	}
	return nil
}

// TexteQRWifi : le texte que les téléphones comprennent en scannant le QR code.
// Les caractères \ ; , : " du nom et du mot de passe doivent être précédés d'un \.
func TexteQRWifi(w models.Wifi) string {
	echapper := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`).Replace
	texte := "WIFI:T:" + w.Securite + ";S:" + echapper(w.SSID) + ";"
	if w.Securite != "nopass" {
		texte += "P:" + echapper(w.MotDePasse) + ";"
	}
	return texte + ";"
}
