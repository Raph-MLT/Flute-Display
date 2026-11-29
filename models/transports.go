package models

import (
	"fmt"
	"math"
	"time"
)

// Depart : un prochain départ affiché sur l'accueil.
type Depart struct {
	Prevu       time.Time // horaire théorique (GTFS)
	Reel        time.Time // horaire avec le retard (= Prevu sans temps réel)
	TempsReel   bool      // true si le temps réel a confirmé ou corrigé l'horaire
	Supprime    bool
	Destination string   // TER : destination finale du train
	Dessert     []string // TER : lesquelles de Saint-Chamas, Istres, Miramas il dessert
}

// Statut : « à l'heure », « +3 min », « supprimé », ou "" pour un horaire seulement prévu.
func (d Depart) Statut() string {
	switch {
	case d.Supprime:
		return "supprimé"
	case !d.TempsReel:
		return ""
	}
	retard := int(math.Round(d.Reel.Sub(d.Prevu).Minutes()))
	if retard <= 0 {
		return "à l'heure"
	}
	return fmt.Sprintf("+%d min", retard)
}

// GroupeDeparts : une ligne (et une direction) avec ses 3 prochains départs.
type GroupeDeparts struct {
	Mode    string // "Métro", "Bus", "Train" : titre de la colonne
	Symbole string // petit symbole au-dessus du titre
	Ligne   string // texte de la pastille : "M1", "50", "TER"
	Classe  string // couleur de la pastille (CSS)
	Titre   string // ex. « Cinq Avenues → La Rose »
	Departs []Depart
}

type BlocTransports struct {
	Groupes []GroupeDeparts
}

// ModeTransport : une colonne de l'accueil (ex. Métro, avec les 2 directions du M1).
type ModeTransport struct {
	Nom     string
	Symbole string
	Groupes []GroupeDeparts
}

// ParMode regroupe les groupes qui se suivent et ont le même mode.
func (b BlocTransports) ParMode() []ModeTransport {
	var modes []ModeTransport
	for _, g := range b.Groupes {
		if n := len(modes); n > 0 && modes[n-1].Nom == g.Mode {
			modes[n-1].Groupes = append(modes[n-1].Groupes, g)
		} else {
			modes = append(modes, ModeTransport{Nom: g.Mode, Symbole: g.Symbole, Groupes: []GroupeDeparts{g}})
		}
	}
	return modes
}
