package services

import (
	"strings"
	"testing"

	"flut-display/models"
)

func TestTexteQRWifi(t *testing.T) {
	cas := []struct {
		wifi    models.Wifi
		attendu string
	}{
		{models.Wifi{SSID: "Coloc", MotDePasse: "motdepasse", Securite: "WPA"}, `WIFI:T:WPA;S:Coloc;P:motdepasse;;`},
		{models.Wifi{SSID: `Ma;Box`, MotDePasse: `a\b,c:d"e`, Securite: "WPA"}, `WIFI:T:WPA;S:Ma\;Box;P:a\\b\,c\:d\"e;;`},
		{models.Wifi{SSID: "Invités", Securite: "nopass"}, `WIFI:T:nopass;S:Invités;;`},
	}
	for _, c := range cas {
		if got := TexteQRWifi(c.wifi); got != c.attendu {
			t.Errorf("%+v : %s, attendu %s", c.wifi, got, c.attendu)
		}
	}
}

func TestAppliquerReglages(t *testing.T) {
	var s models.Settings
	cas := map[string]struct {
		appliquer func() error
		erreur    bool
	}{
		"diaporama 8 s":          {func() error { return AppliquerAffichage(&s, "diaporama", 8) }, false},
		"affichage inconnu":      {func() error { return AppliquerAffichage(&s, "cinema", 8) }, true},
		"photo 2 s":              {func() error { return AppliquerAffichage(&s, "infos", 2) }, true},
		"wifi WPA":               {func() error { return AppliquerWifi(&s, "Coloc", "12345678", "WPA") }, false},
		"wifi WPA trop court":    {func() error { return AppliquerWifi(&s, "Coloc", "1234567", "WPA") }, true},
		"wifi désactivé":         {func() error { return AppliquerWifi(&s, "", "", "WPA") }, false},
		"wifi sans mot de passe": {func() error { return AppliquerWifi(&s, "Invités", "ignoré", "nopass") }, false},
		"wifi SSID 33 octets":    {func() error { return AppliquerWifi(&s, strings.Repeat("a", 33), "12345678", "WPA") }, true},
		"sécurité inconnue":      {func() error { return AppliquerWifi(&s, "Coloc", "12345678", "WPA9") }, true},
		"timers ok":              {func() error { return AppliquerTimers(&s, 15, 25, 5, 15, 4) }, false},
		"pas de 7 s":             {func() error { return AppliquerTimers(&s, 7, 25, 5, 15, 4) }, true},
		"travail 0 min":          {func() error { return AppliquerTimers(&s, 15, 0, 5, 15, 4) }, true},
		"11 cycles":              {func() error { return AppliquerTimers(&s, 15, 25, 5, 15, 11) }, true},
		"météo virgule":          {func() error { return AppliquerMeteo(&s, "Marseille", "43,304", " 5.399 ") }, false},
		"météo sans nom":         {func() error { return AppliquerMeteo(&s, " ", "43.3", "5.4") }, true},
		"latitude 91":            {func() error { return AppliquerMeteo(&s, "Pôle", "91", "0") }, true},
		"longitude texte":        {func() error { return AppliquerMeteo(&s, "Marseille", "43.3", "est") }, true},
	}
	for nom, c := range cas {
		if err := c.appliquer(); (err != nil) != c.erreur {
			t.Errorf("%s : %v", nom, err)
		}
	}

	// Les valeurs tapées sont bien recopiées (pour être réaffichées en cas d'erreur).
	AppliquerMeteo(&s, "Marseille", "43,304", "5.399")
	if s.Meteo.Latitude != 43.304 {
		t.Errorf("latitude : %v", s.Meteo.Latitude)
	}
	AppliquerWifi(&s, "Invités", "ignoré", "nopass")
	if s.Wifi.MotDePasse != "" {
		t.Error("un réseau sans sécurité ne doit pas garder de mot de passe")
	}
}
