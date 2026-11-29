package models

import "time"

// PageAccueil : données envoyées au template accueil.html.
type PageAccueil struct {
	Maintenant time.Time
	Meteo      *Meteo          // nil si la météo est indisponible
	Notes      *BlocNotes      // nil si notes.json est illisible
	Wifi       Wifi            // QR code affiché si un SSID est configuré
	Transports *BlocTransports // nil tant que les horaires ne sont pas chargés
}

// BlocNotes : les post-it affichés sur l'accueil (12 maximum).
type BlocNotes struct {
	Notes  []Note
	Autres int // nombre de post-it en plus, non affichés
}

// PageParametres : la page /parametres.
type PageParametres struct {
	Settings Settings
	Erreurs  map[string]string // message d'erreur par section : "colocs", "wifi", "timers"...
	Photos   []string          // noms des photos du diaporama
}

// PageSport : toutes les pages du sport. Selon la page, Categorie et Programme sont remplis ou non.
type PageSport struct {
	Coloc       Coloc
	Donnees     ProgrammesColoc
	Categorie   Categorie
	Programme   Programme // ID vide = nouveau programme
	Seances     []Seance  // page Historique
	PasSecondes int       // mode séance : boutons +X s / −X s du timer de repos
	Erreur      string
}

// ExerciceVide : la ligne ajoutée par « + Ajouter un exercice » (appelée depuis le template).
func (PageSport) ExerciceVide() Exercice {
	return Exercice{Series: 3, Reps: 10}
}

// PageNote : formulaire de création / modification d'un post-it.
type PageNote struct {
	ID         string // vide pour une création
	Texte      string
	Signature  string
	DureeJours int // 0 = illimitée
	Erreur     string
}
