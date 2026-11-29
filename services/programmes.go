package services

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"flut-display/models"
	"flut-display/storage"
)

var (
	ErrCategorieIntrouvable = fmt.Errorf("catégorie %w", ErrIntrouvable)
	ErrProgrammeIntrouvable = fmt.Errorf("programme %w", ErrIntrouvable)
)

var tempsParDefaut = []int{60, 90, 120}

const maxExercices = 30

// ----- Lecture -----

// DonneesColoc renvoie le coloc et son sport (ErrColocIntrouvable s'il n'existe pas).
func DonneesColoc(colocID string) (models.Coloc, models.ProgrammesColoc, error) {
	coloc, err := TrouverColoc(colocID)
	if err != nil {
		return models.Coloc{}, models.ProgrammesColoc{}, err
	}
	tous, err := storage.Programmes.Lire()
	if err != nil {
		return models.Coloc{}, models.ProgrammesColoc{}, err
	}
	return coloc, avecDefauts(tous[colocID]), nil
}

func TrouverCategorie(donnees models.ProgrammesColoc, catID string) (models.Categorie, error) {
	i := indexCategorie(&donnees, catID)
	if i < 0 {
		return models.Categorie{}, ErrCategorieIntrouvable
	}
	return donnees.Categories[i], nil
}

// TrouverProgramme renvoie aussi sa catégorie (pour le bouton Retour).
func TrouverProgramme(donnees models.ProgrammesColoc, progID string) (models.Categorie, models.Programme, error) {
	ci, pi := indexProgramme(&donnees, progID)
	if ci < 0 {
		return models.Categorie{}, models.Programme{}, ErrProgrammeIntrouvable
	}
	return donnees.Categories[ci], donnees.Categories[ci].Programmes[pi], nil
}

// ----- Validation -----

func validerNomCategorie(nom string) string {
	switch {
	case nom == "":
		return "Le nom de la catégorie est obligatoire."
	case utf8.RuneCountInString(nom) > 30:
		return "Le nom de la catégorie ne doit pas dépasser 30 caractères."
	}
	return ""
}

func ValiderProgramme(p models.Programme) string {
	switch {
	case p.Nom == "":
		return "Le nom du programme est obligatoire."
	case utf8.RuneCountInString(p.Nom) > 50:
		return "Le nom du programme ne doit pas dépasser 50 caractères."
	case p.Repos < 10 || p.Repos > 600:
		return "Le temps de repos doit être entre 10 et 600 secondes."
	case len(p.Exercices) == 0:
		return "Ajoute au moins un exercice."
	case len(p.Exercices) > maxExercices:
		return fmt.Sprintf("%d exercices maximum.", maxExercices)
	}
	for i, e := range p.Exercices {
		debut := fmt.Sprintf("Exercice %d : ", i+1)
		switch {
		case e.Nom == "":
			return debut + "le nom est obligatoire."
		case utf8.RuneCountInString(e.Nom) > 50:
			return debut + "le nom ne doit pas dépasser 50 caractères."
		case e.Series < 1 || e.Series > 20:
			return debut + "le nombre de séries doit être entre 1 et 20."
		case e.Reps < 1 || e.Reps > 100:
			return debut + "le nombre de répétitions doit être entre 1 et 100."
		}
	}
	return ""
}

// LireTemps transforme « 60 90, 120 » en [60, 90, 120].
func LireTemps(texte string) ([]int, string) {
	morceaux := strings.FieldsFunc(texte, func(r rune) bool { return r == ' ' || r == ',' || r == ';' })
	if len(morceaux) == 0 || len(morceaux) > 6 {
		return nil, "Indique entre 1 et 6 durées, par exemple : 60 90 120."
	}
	var temps []int
	for _, m := range morceaux {
		n, err := strconv.Atoi(m)
		if err != nil || n < 10 || n > 600 {
			return nil, "« " + m + " » n'est pas une durée valide (entre 10 et 600 secondes)."
		}
		temps = append(temps, n)
	}
	return temps, ""
}

// ----- Modifications -----

func ModifierTemps(colocID, texte string) error {
	temps, message := LireTemps(texte)
	if message != "" {
		return ErreurSaisie{message}
	}
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		pc.TempsPredefinis = temps
		return nil
	})
}

func CreerCategorie(colocID, nom string) error {
	nom = strings.TrimSpace(nom)
	if message := validerNomCategorie(nom); message != "" {
		return ErreurSaisie{message}
	}
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		pc.Categories = append(pc.Categories, models.Categorie{ID: storage.NouvelID(), Nom: nom, Programmes: []models.Programme{}})
		return nil
	})
}

func RenommerCategorie(colocID, catID, nom string) error {
	nom = strings.TrimSpace(nom)
	if message := validerNomCategorie(nom); message != "" {
		return ErreurSaisie{message}
	}
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		i := indexCategorie(pc, catID)
		if i < 0 {
			return ErrCategorieIntrouvable
		}
		pc.Categories[i].Nom = nom
		return nil
	})
}

// SupprimerCategorie supprime aussi tous ses programmes.
func SupprimerCategorie(colocID, catID string) error {
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		pc.Categories = slices.DeleteFunc(pc.Categories, func(c models.Categorie) bool { return c.ID == catID })
		return nil
	})
}

// CreerProgramme renvoie l'id du nouveau programme.
func CreerProgramme(colocID, catID string, p models.Programme) (string, error) {
	if message := ValiderProgramme(p); message != "" {
		return "", ErreurSaisie{message}
	}
	p.ID = storage.NouvelID()
	donnerIDsExercices(&p)
	err := modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		i := indexCategorie(pc, catID)
		if i < 0 {
			return ErrCategorieIntrouvable
		}
		pc.Categories[i].Programmes = append(pc.Categories[i].Programmes, p)
		return nil
	})
	return p.ID, err
}

func ModifierProgramme(colocID, progID string, p models.Programme) error {
	if message := ValiderProgramme(p); message != "" {
		return ErreurSaisie{message}
	}
	p.ID = progID
	donnerIDsExercices(&p)
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		ci, pi := indexProgramme(pc, progID)
		if ci < 0 {
			return ErrProgrammeIntrouvable
		}
		pc.Categories[ci].Programmes[pi] = p
		return nil
	})
}

func SupprimerProgramme(colocID, progID string) error {
	return modifierColoc(colocID, func(pc *models.ProgrammesColoc) error {
		ci, pi := indexProgramme(pc, progID)
		if ci < 0 {
			return ErrProgrammeIntrouvable
		}
		pc.Categories[ci].Programmes = slices.Delete(pc.Categories[ci].Programmes, pi, pi+1)
		return nil
	})
}

// SupprimerProgrammesDuColoc est appelé quand on supprime un coloc (son historique est gardé).
func SupprimerProgrammesDuColoc(colocID string) error {
	return storage.Programmes.Modifier(func(tous *map[string]models.ProgrammesColoc) error {
		delete(*tous, colocID)
		return nil
	})
}

// ----- Outils internes -----

// modifierColoc vérifie que le coloc existe, puis modifie son sport sous le verrou du fichier.
func modifierColoc(colocID string, modif func(*models.ProgrammesColoc) error) error {
	if _, err := TrouverColoc(colocID); err != nil {
		return err
	}
	return storage.Programmes.Modifier(func(tous *map[string]models.ProgrammesColoc) error {
		if *tous == nil {
			*tous = map[string]models.ProgrammesColoc{}
		}
		pc := avecDefauts((*tous)[colocID])
		if err := modif(&pc); err != nil {
			return err
		}
		(*tous)[colocID] = pc
		return nil
	})
}

func avecDefauts(pc models.ProgrammesColoc) models.ProgrammesColoc {
	if len(pc.TempsPredefinis) == 0 {
		pc.TempsPredefinis = slices.Clone(tempsParDefaut)
	}
	if pc.Categories == nil {
		pc.Categories = []models.Categorie{}
	}
	return pc
}

// Les exercices reçoivent de nouveaux ids à chaque enregistrement :
// rien ne les référence (une séance recopie les noms, pas les ids).
func donnerIDsExercices(p *models.Programme) {
	for i := range p.Exercices {
		p.Exercices[i].ID = storage.NouvelID()
	}
}

func indexCategorie(pc *models.ProgrammesColoc, catID string) int {
	return slices.IndexFunc(pc.Categories, func(c models.Categorie) bool { return c.ID == catID })
}

func indexProgramme(pc *models.ProgrammesColoc, progID string) (int, int) {
	for ci, c := range pc.Categories {
		for pi, p := range c.Programmes {
			if p.ID == progID {
				return ci, pi
			}
		}
	}
	return -1, -1
}
