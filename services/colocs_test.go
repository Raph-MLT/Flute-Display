package services

import (
	"errors"
	"strings"
	"testing"

	"flut-display/storage"
)

func TestColocs(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}

	if err := AjouterColoc("  Raphaël  "); err != nil {
		t.Fatal(err)
	}
	AjouterColoc("Léa")

	var saisie ErreurSaisie
	refus := map[string]string{
		"vide":                 "   ",
		"31 caractères":        strings.Repeat("é", 31),
		"doublon (majuscules)": "RAPHAËL",
	}
	for nom, prenom := range refus {
		if err := AjouterColoc(prenom); !errors.As(err, &saisie) {
			t.Errorf("%s : %v, attendu une ErreurSaisie", nom, err)
		}
	}

	reglages, _ := storage.Settings.Lire()
	if len(reglages.Colocs) != 2 || reglages.Colocs[0].Nom != "Raphaël" {
		t.Fatalf("colocs : %+v", reglages.Colocs)
	}
	raph, lea := reglages.Colocs[0].ID, reglages.Colocs[1].ID

	if err := RenommerColoc(raph, "raphaël"); err != nil {
		t.Errorf("changer ses propres majuscules doit marcher : %v", err)
	}
	if err := RenommerColoc(raph, "léa"); !errors.As(err, &saisie) {
		t.Errorf("prendre le prénom d'un autre : %v, attendu une ErreurSaisie", err)
	}
	if err := RenommerColoc("inconnu", "Tom"); !errors.Is(err, ErrColocIntrouvable) {
		t.Errorf("renommer un inconnu : %v", err)
	}

	SupprimerColoc(lea)
	SupprimerColoc(lea) // double appui : pas d'erreur
	reglages, _ = storage.Settings.Lire()
	if len(reglages.Colocs) != 1 || reglages.Colocs[0].Nom != "raphaël" {
		t.Errorf("après suppression : %+v", reglages.Colocs)
	}
}
