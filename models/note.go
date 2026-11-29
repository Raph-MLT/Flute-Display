package models

import "time"

// Note : un post-it, tel qu'enregistré dans data/notes.json.
type Note struct {
	ID        string     `json:"id"`
	Texte     string     `json:"texte"`
	Signature string     `json:"signature"`
	CreeLe    time.Time  `json:"creeLe"`
	ExpireLe  *time.Time `json:"expireLe"` // nil (null en JSON) = jamais
}
