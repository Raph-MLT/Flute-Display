package services

import (
	"errors"
	"testing"
	"time"

	"flut-display/models"
	"flut-display/storage"
)

func TestConstruireSeance(t *testing.T) {
	maintenant := time.Date(2026, 11, 28, 19, 0, 0, 0, time.UTC)
	coloc := models.Coloc{ID: "a1", Nom: "Raphaël"}
	categorie := models.Categorie{Nom: "Pecs"}
	programme := programmeValide() // Pompes 4×12, Dips 3×10

	valide := SeanceRecue{
		Debut:        maintenant.Add(-42 * time.Minute),
		Fin:          maintenant,
		SeriesFaites: []int{4, 2},
	}
	seance, message := ConstruireSeance(coloc, categorie, programme, valide, maintenant)
	if message != "" {
		t.Fatal(message)
	}
	if seance.ProgrammeNom != "Pecs lourd" || seance.Exercices[1].Nom != "Dips" ||
		seance.Exercices[1].SeriesPrevues != 3 || seance.Exercices[1].SeriesFaites != 2 ||
		seance.TotalFaites() != 6 || seance.TotalPrevues() != 7 {
		t.Errorf("séance mal construite : %+v", seance)
	}

	refus := map[string]func(*SeanceRecue){
		"exercice en trop":         func(r *SeanceRecue) { r.SeriesFaites = []int{4, 2, 1} },
		"fin avant le début":       func(r *SeanceRecue) { r.Fin = r.Debut.Add(-time.Minute) },
		"pas de début":             func(r *SeanceRecue) { r.Debut = time.Time{} },
		"7 heures":                 func(r *SeanceRecue) { r.Debut = r.Fin.Add(-7 * time.Hour) },
		"fin dans le futur":        func(r *SeanceRecue) { r.Fin = maintenant.Add(time.Hour) },
		"plus de séries que prévu": func(r *SeanceRecue) { r.SeriesFaites = []int{5, 0} },
		"séries négatives":         func(r *SeanceRecue) { r.SeriesFaites = []int{-1, 3} },
		"aucune série faite":       func(r *SeanceRecue) { r.SeriesFaites = []int{0, 0} },
	}
	for nom, modif := range refus {
		recue := valide
		recue.SeriesFaites = []int{4, 2}
		modif(&recue)
		if _, message := ConstruireSeance(coloc, categorie, programme, recue, maintenant); message == "" {
			t.Errorf("%s : aurait dû être refusé", nom)
		}
	}
}

func TestHistorique(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	AjouterColoc("Raphaël")
	reglages, _ := storage.Settings.Lire()
	raph := reglages.Colocs[0].ID
	CreerCategorie(raph, "Pecs")
	_, donnees, _ := DonneesColoc(raph)
	progID, _ := CreerProgramme(raph, donnees.Categories[0].ID, programmeValide())

	maintenant := time.Now()
	envoyer := func(ilYA time.Duration) (string, error) {
		return EnregistrerSeance(SeanceRecue{
			ColocID: raph, ProgrammeID: progID,
			Debut: maintenant.Add(-ilYA - 30*time.Minute), Fin: maintenant.Add(-ilYA),
			SeriesFaites: []int{4, 3},
		}, maintenant)
	}
	ancienne, err := envoyer(48 * time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	recente, _ := envoyer(0)

	if _, err := EnregistrerSeance(SeanceRecue{ColocID: raph, ProgrammeID: "inconnu"}, maintenant); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("programme inconnu : %v", err)
	}

	seances, _ := SeancesDuColoc(raph)
	if len(seances) != 2 || seances[0].ID != recente || seances[1].ID != ancienne {
		t.Fatalf("ordre de l'historique : %+v", seances)
	}

	SupprimerSeance("autre-coloc", recente) // ne doit rien supprimer
	SupprimerSeance(raph, ancienne)
	seances, _ = SeancesDuColoc(raph)
	if len(seances) != 1 || seances[0].ID != recente {
		t.Errorf("après suppression : %+v", seances)
	}

	// Supprimer le coloc garde son historique.
	SupprimerColoc(raph)
	if seances, _ = SeancesDuColoc(raph); len(seances) != 1 {
		t.Errorf("l'historique a disparu avec le coloc")
	}
}
