package models

// ProgrammesColoc : tout le sport d'un coloc. Dans programmes.json,
// c'est la valeur associée à l'id du coloc.
type ProgrammesColoc struct {
	TempsPredefinis []int       `json:"tempsPredefinis"` // en secondes, ex. [60, 90, 120]
	Categories      []Categorie `json:"categories"`
}

type Categorie struct {
	ID         string      `json:"id"`
	Nom        string      `json:"nom"`
	Programmes []Programme `json:"programmes"`
}

type Programme struct {
	ID        string     `json:"id"`
	Nom       string     `json:"nom"`
	Repos     int        `json:"repos"` // secondes de repos entre deux séries
	Exercices []Exercice `json:"exercices"`
}

type Exercice struct {
	ID     string `json:"id"`
	Nom    string `json:"nom"`
	Series int    `json:"series"`
	Reps   int    `json:"reps"`
}
