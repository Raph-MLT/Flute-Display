package services

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"flut-display/models"
	"flut-display/storage"
)

func programmeValide() models.Programme {
	return models.Programme{
		Nom:   "Pecs lourd",
		Repos: 90,
		Exercices: []models.Exercice{
			{Nom: "Pompes", Series: 4, Reps: 12},
			{Nom: "Dips", Series: 3, Reps: 10},
		},
	}
}

func TestValiderProgramme(t *testing.T) {
	cas := map[string]struct {
		modif  func(*models.Programme)
		erreur bool
	}{
		"valide":            {func(p *models.Programme) {}, false},
		"nom vide":          {func(p *models.Programme) { p.Nom = "" }, true},
		"nom trop long":     {func(p *models.Programme) { p.Nom = strings.Repeat("é", 51) }, true},
		"repos 9 s":         {func(p *models.Programme) { p.Repos = 9 }, true},
		"repos 600 s":       {func(p *models.Programme) { p.Repos = 600 }, false},
		"repos 601 s":       {func(p *models.Programme) { p.Repos = 601 }, true},
		"aucun exercice":    {func(p *models.Programme) { p.Exercices = nil }, true},
		"31 exercices":      {func(p *models.Programme) { p.Exercices = make([]models.Exercice, 31) }, true},
		"exercice sans nom": {func(p *models.Programme) { p.Exercices[1].Nom = "" }, true},
		"0 série":           {func(p *models.Programme) { p.Exercices[0].Series = 0 }, true},
		"21 séries":         {func(p *models.Programme) { p.Exercices[0].Series = 21 }, true},
		"100 reps":          {func(p *models.Programme) { p.Exercices[0].Reps = 100 }, false},
		"101 reps":          {func(p *models.Programme) { p.Exercices[0].Reps = 101 }, true},
	}
	for nom, c := range cas {
		p := programmeValide()
		c.modif(&p)
		if message := ValiderProgramme(p); (message != "") != c.erreur {
			t.Errorf("%s : message %q", nom, message)
		}
	}
}

func TestLireTemps(t *testing.T) {
	if temps, message := LireTemps(" 60, 90 ;120 "); message != "" || !slices.Equal(temps, []int{60, 90, 120}) {
		t.Errorf("obtenu %v %q", temps, message)
	}
	for _, refuse := range []string{"", "5", "601", "abc", "10 20 30 40 50 60 70"} {
		if _, message := LireTemps(refuse); message == "" {
			t.Errorf("%q aurait dû être refusé", refuse)
		}
	}
}

// Parcours complet avec de vrais fichiers.
func TestCycleDeVieDuSport(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	AjouterColoc("Raphaël")
	reglages, _ := storage.Settings.Lire()
	raph := reglages.Colocs[0].ID

	// Un coloc sans rien a les temps par défaut.
	_, donnees, err := DonneesColoc(raph)
	if err != nil || !slices.Equal(donnees.TempsPredefinis, []int{60, 90, 120}) {
		t.Fatalf("défauts : %+v, %v", donnees, err)
	}
	if _, _, err := DonneesColoc("inconnu"); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("coloc inconnu : %v", err)
	}

	if err := CreerCategorie(raph, "  Pecs "); err != nil {
		t.Fatal(err)
	}
	_, donnees, _ = DonneesColoc(raph)
	pecs := donnees.Categories[0]
	if pecs.Nom != "Pecs" {
		t.Errorf("catégorie : %+v", pecs)
	}

	progID, err := CreerProgramme(raph, pecs.ID, programmeValide())
	if err != nil {
		t.Fatal(err)
	}
	var saisie ErreurSaisie
	if _, err := CreerProgramme(raph, pecs.ID, models.Programme{}); !errors.As(err, &saisie) {
		t.Errorf("programme vide : %v, attendu une ErreurSaisie", err)
	}
	if _, err := CreerProgramme(raph, "inconnue", programmeValide()); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("catégorie inconnue : %v", err)
	}

	modifie := programmeValide()
	modifie.Nom = "Pecs léger"
	if err := ModifierProgramme(raph, progID, modifie); err != nil {
		t.Fatal(err)
	}
	_, donnees, _ = DonneesColoc(raph)
	cat, prog, err := TrouverProgramme(donnees, progID)
	if err != nil || cat.ID != pecs.ID || prog.Nom != "Pecs léger" || prog.Exercices[0].ID == "" {
		t.Errorf("après modification : %+v, %+v, %v", cat, prog, err)
	}

	// Supprimer la catégorie supprime son programme.
	SupprimerCategorie(raph, pecs.ID)
	_, donnees, _ = DonneesColoc(raph)
	if _, _, err := TrouverProgramme(donnees, progID); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("le programme a survécu à sa catégorie")
	}

	// Supprimer le coloc supprime ses programmes.
	CreerCategorie(raph, "Jambes")
	SupprimerColoc(raph)
	tous, _ := storage.Programmes.Lire()
	if _, existe := tous[raph]; existe {
		t.Error("les programmes du coloc supprimé sont encore dans le fichier")
	}
}
