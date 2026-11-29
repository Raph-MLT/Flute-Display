package storage

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"

	"flut-display/models"
)

// Un seul Fichier par fichier JSON, partagé par tout le programme.
var (
	Settings   *Fichier[models.Settings]
	Notes      *Fichier[[]models.Note]
	Programmes *Fichier[map[string]models.ProgrammesColoc] // clé : id du coloc
	Seances    *Fichier[[]models.Seance]
	Pomodoro   *Fichier[models.Pomodoro]

	DossierPhotos string // data/photos : les photos du diaporama
	DossierGTFS   string // data/gtfs : l'archive des horaires de transport
)

var settingsParDefaut = models.Settings{
	Colocs:                 []models.Coloc{},
	Affichage:              "infos",
	DiaporamaIntervalleSec: 8,
	Wifi:                   models.Wifi{Securite: "WPA"},
	Timer:                  models.Timer{PasSecondes: 15},
	Pomodoro:               models.PomodoroReglages{TravailMin: 25, PauseMin: 5, GrandePauseMin: 15, CyclesAvantGrandePause: 4},
	Meteo:                  models.MeteoReglages{NomLieu: "Marseille", Latitude: 43.304, Longitude: 5.399},
}

// Init crée le dossier de données s'il n'existe pas et prépare les fichiers JSON.
func Init(dossier string) error {
	DossierPhotos = filepath.Join(dossier, "photos")
	DossierGTFS = filepath.Join(dossier, "gtfs")
	for _, d := range []string{DossierPhotos, DossierGTFS} {
		if err := os.MkdirAll(d, 0o755); err != nil { // crée aussi le dossier data
			return err
		}
	}
	Settings = Nouveau(filepath.Join(dossier, "settings.json"), settingsParDefaut)
	Notes = Nouveau(filepath.Join(dossier, "notes.json"), []models.Note{})
	Programmes = Nouveau(filepath.Join(dossier, "programmes.json"), map[string]models.ProgrammesColoc{})
	Seances = Nouveau(filepath.Join(dossier, "seances.json"), []models.Seance{})
	Pomodoro = Nouveau(filepath.Join(dossier, "pomodoro.json"), models.Pomodoro{Phase: "travail", Cycle: 1, ResteSecondes: 25 * 60})
	_, err := Settings.Lire() // crée settings.json au premier lancement
	return err
}

// NouvelID renvoie un identifiant aléatoire court (12 caractères hexadécimaux).
func NouvelID() string {
	b := make([]byte, 6)
	rand.Read(b) // ne renvoie jamais d'erreur depuis Go 1.24
	return hex.EncodeToString(b)
}
