package models

import "time"

// Pomodoro : l'état du Pomodoro, dans data/pomodoro.json.
// Il est sur le serveur pour être le même sur tous les appareils et survivre à un rechargement.
type Pomodoro struct {
	Phase         string     `json:"phase"` // "travail", "pause" ou "grandePause"
	Cycle         int        `json:"cycle"` // numéro de la séance de travail (1 à cyclesAvantGrandePause)
	EnCours       bool       `json:"enCours"`
	FinPrevue     *time.Time `json:"finPrevue"`     // nil si arrêté
	ResteSecondes int        `json:"resteSecondes"` // temps restant (mis à jour à chaque lecture)
}
