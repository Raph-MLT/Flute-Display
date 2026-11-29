package services

import (
	"slices"
	"sort"
	"time"

	"flut-display/models"
	"flut-display/storage"
)

// SeanceRecue : ce que le navigateur envoie à la fin d'une séance (POST /api/seances).
// Il n'envoie que les séries faites : les noms, reps et séries prévues sont repris
// du programme côté serveur, on ne fait pas confiance au navigateur pour ça.
type SeanceRecue struct {
	ColocID      string    `json:"colocId"`
	ProgrammeID  string    `json:"programmeId"`
	Debut        time.Time `json:"debut"`
	Fin          time.Time `json:"fin"`
	SeriesFaites []int     `json:"seriesFaites"` // une case par exercice, dans l'ordre du programme
}

const dureeMaxSeance = 6 * time.Hour

// EnregistrerSeance valide la séance reçue et l'ajoute à l'historique. Renvoie son id.
func EnregistrerSeance(recue SeanceRecue, maintenant time.Time) (string, error) {
	coloc, donnees, err := DonneesColoc(recue.ColocID)
	if err != nil {
		return "", err
	}
	categorie, programme, err := TrouverProgramme(donnees, recue.ProgrammeID)
	if err != nil {
		return "", err
	}
	seance, message := ConstruireSeance(coloc, categorie, programme, recue, maintenant)
	if message != "" {
		return "", ErreurSaisie{message}
	}
	seance.ID = storage.NouvelID()
	err = storage.Seances.Modifier(func(seances *[]models.Seance) error {
		*seances = append(*seances, seance)
		return nil
	})
	return seance.ID, err
}

// ConstruireSeance vérifie les données reçues et fabrique la séance à enregistrer.
// Renvoie un message d'erreur lisible si quelque chose ne va pas.
func ConstruireSeance(coloc models.Coloc, categorie models.Categorie, programme models.Programme, recue SeanceRecue, maintenant time.Time) (models.Seance, string) {
	switch {
	case len(recue.SeriesFaites) != len(programme.Exercices):
		return models.Seance{}, "Le programme a été modifié pendant la séance."
	case recue.Debut.IsZero() || !recue.Fin.After(recue.Debut):
		return models.Seance{}, "Dates de séance invalides."
	case recue.Fin.Sub(recue.Debut) > dureeMaxSeance:
		return models.Seance{}, "Séance trop longue (6 h maximum)."
	case recue.Fin.After(maintenant.Add(5 * time.Minute)):
		return models.Seance{}, "La date de fin est dans le futur."
	}

	seance := models.Seance{
		ColocID:      coloc.ID,
		ColocNom:     coloc.Nom,
		CategorieNom: categorie.Nom,
		ProgrammeNom: programme.Nom,
		// Le navigateur envoie l'heure en UTC : on la range à l'heure locale du serveur.
		Debut: recue.Debut.Local().Truncate(time.Second),
		Fin:   recue.Fin.Local().Truncate(time.Second),
	}
	for i, e := range programme.Exercices {
		faites := recue.SeriesFaites[i]
		if faites < 0 || faites > e.Series {
			return models.Seance{}, "Nombre de séries faites invalide."
		}
		seance.Exercices = append(seance.Exercices, models.ExerciceFait{
			Nom: e.Nom, Reps: e.Reps, SeriesPrevues: e.Series, SeriesFaites: faites,
		})
	}
	if seance.TotalFaites() == 0 {
		return models.Seance{}, "Aucune série faite : la séance n'est pas enregistrée."
	}
	return seance, ""
}

// SeancesDuColoc : son historique, les plus récentes d'abord.
func SeancesDuColoc(colocID string) ([]models.Seance, error) {
	toutes, err := storage.Seances.Lire()
	if err != nil {
		return nil, err
	}
	var seances []models.Seance
	for _, s := range toutes {
		if s.ColocID == colocID {
			seances = append(seances, s)
		}
	}
	sort.Slice(seances, func(i, j int) bool { return seances[i].Debut.After(seances[j].Debut) })
	return seances, nil
}

// SupprimerSeance ne supprime que si la séance appartient bien à ce coloc.
func SupprimerSeance(colocID, id string) error {
	return storage.Seances.Modifier(func(seances *[]models.Seance) error {
		*seances = slices.DeleteFunc(*seances, func(s models.Seance) bool { return s.ID == id && s.ColocID == colocID })
		return nil
	})
}
