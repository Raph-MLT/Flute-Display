package models

import "time"

// Seance : une séance terminée, telle qu'enregistrée dans data/seances.json.
// Les noms sont recopiés : l'historique reste lisible si le programme change ou disparaît.
type Seance struct {
	ID           string         `json:"id"`
	ColocID      string         `json:"colocId"`
	ColocNom     string         `json:"colocNom"`
	CategorieNom string         `json:"categorieNom"`
	ProgrammeNom string         `json:"programmeNom"`
	Debut        time.Time      `json:"debut"`
	Fin          time.Time      `json:"fin"`
	Exercices    []ExerciceFait `json:"exercices"`
}

type ExerciceFait struct {
	Nom           string `json:"nom"`
	Reps          int    `json:"reps"`
	SeriesPrevues int    `json:"seriesPrevues"`
	SeriesFaites  int    `json:"seriesFaites"`
}

// TotalFaites et TotalPrevues : utilisés par la page Historique.
func (s Seance) TotalFaites() int {
	total := 0
	for _, e := range s.Exercices {
		total += e.SeriesFaites
	}
	return total
}

func (s Seance) TotalPrevues() int {
	total := 0
	for _, e := range s.Exercices {
		total += e.SeriesPrevues
	}
	return total
}
