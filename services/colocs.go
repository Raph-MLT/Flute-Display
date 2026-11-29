package services

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"flut-display/models"
	"flut-display/storage"
)

var ErrColocIntrouvable = fmt.Errorf("coloc %w", ErrIntrouvable)

func TrouverColoc(id string) (models.Coloc, error) {
	reglages, err := storage.Settings.Lire()
	if err != nil {
		return models.Coloc{}, err
	}
	i := slices.IndexFunc(reglages.Colocs, func(c models.Coloc) bool { return c.ID == id })
	if i < 0 {
		return models.Coloc{}, ErrColocIntrouvable
	}
	return reglages.Colocs[i], nil
}

// validerNomColoc vérifie le prénom. idIgnore permet de renommer un coloc
// en changeant juste les majuscules sans qu'il se compare à lui-même.
func validerNomColoc(nom string, colocs []models.Coloc, idIgnore string) string {
	switch {
	case nom == "":
		return "Le prénom est obligatoire."
	case utf8.RuneCountInString(nom) > 30:
		return "Le prénom ne doit pas dépasser 30 caractères."
	}
	for _, c := range colocs {
		if c.ID != idIgnore && strings.EqualFold(c.Nom, nom) {
			return "« " + nom + " » existe déjà."
		}
	}
	return ""
}

// La validation se fait dans Modifier : la vérification « existe déjà »
// et l'ajout se font sous le même verrou.
func AjouterColoc(nom string) error {
	nom = strings.TrimSpace(nom)
	return storage.Settings.Modifier(func(s *models.Settings) error {
		if message := validerNomColoc(nom, s.Colocs, ""); message != "" {
			return ErreurSaisie{message}
		}
		s.Colocs = append(s.Colocs, models.Coloc{ID: storage.NouvelID(), Nom: nom})
		return nil
	})
}

func RenommerColoc(id, nom string) error {
	nom = strings.TrimSpace(nom)
	return storage.Settings.Modifier(func(s *models.Settings) error {
		i := slices.IndexFunc(s.Colocs, func(c models.Coloc) bool { return c.ID == id })
		if i < 0 {
			return ErrColocIntrouvable
		}
		if message := validerNomColoc(nom, s.Colocs, id); message != "" {
			return ErreurSaisie{message}
		}
		s.Colocs[i].Nom = nom
		return nil
	})
}

// SupprimerColoc supprime aussi ses programmes de sport (son historique de séances est gardé).
// Pas d'erreur si le coloc n'existe déjà plus (double appui).
func SupprimerColoc(id string) error {
	err := storage.Settings.Modifier(func(s *models.Settings) error {
		s.Colocs = slices.DeleteFunc(s.Colocs, func(c models.Coloc) bool { return c.ID == id })
		return nil
	})
	if err != nil {
		return err
	}
	return SupprimerProgrammesDuColoc(id)
}
