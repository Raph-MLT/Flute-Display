package services

import (
	"errors"
	"strings"
	"testing"
	"time"

	"flut-display/models"
	"flut-display/storage"
)

func TestExpiree(t *testing.T) {
	maintenant := time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
	avant, apres := maintenant.Add(-time.Minute), maintenant.Add(time.Minute)

	cas := []struct {
		nom      string
		expireLe *time.Time
		attendu  bool
	}{
		{"sans expiration", nil, false},
		{"expire dans 1 min", &apres, false},
		{"expirée depuis 1 min", &avant, true},
		{"expire pile maintenant", &maintenant, true},
	}
	for _, c := range cas {
		if got := Expiree(models.Note{ExpireLe: c.expireLe}, maintenant); got != c.attendu {
			t.Errorf("%s : %v, attendu %v", c.nom, got, c.attendu)
		}
	}
}

func TestNotesActivesFiltreEtTrie(t *testing.T) {
	maintenant := time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
	hier := maintenant.Add(-24 * time.Hour)
	notes := []models.Note{
		{ID: "vieille", CreeLe: maintenant.Add(-3 * time.Hour)},
		{ID: "expiree", CreeLe: maintenant.Add(-time.Hour), ExpireLe: &hier},
		{ID: "recente", CreeLe: maintenant.Add(-time.Minute)},
	}

	actives := NotesActives(notes, maintenant)
	if len(actives) != 2 || actives[0].ID != "recente" || actives[1].ID != "vieille" {
		t.Errorf("obtenu %+v", actives)
	}
}

func TestValiderNote(t *testing.T) {
	cas := []struct {
		nom              string
		texte, signature string
		duree            int
		erreurAttendue   bool
	}{
		{"ok", "Qui a fini le lait ?", "R.", 5, false},
		{"illimitée", "Coucou", "R.", 0, false},
		{"200 caractères accentués", strings.Repeat("é", 200), "R.", 5, false},
		{"texte vide", "", "R.", 5, true},
		{"texte trop long", strings.Repeat("é", 201), "R.", 5, true},
		{"signature vide", "Coucou", "", 5, true},
		{"signature trop longue", "Coucou", strings.Repeat("a", 21), 5, true},
		{"durée inventée", "Coucou", "R.", 7, true},
	}
	for _, c := range cas {
		message := ValiderNote(c.texte, c.signature, c.duree)
		if (message != "") != c.erreurAttendue {
			t.Errorf("%s : message %q", c.nom, message)
		}
	}
}

func TestDureeProposee(t *testing.T) {
	maintenant := time.Now()
	dans := func(jours float64) *time.Time {
		d := maintenant.Add(time.Duration(jours * 24 * float64(time.Hour)))
		return &d
	}
	cas := map[string]struct {
		expireLe *time.Time
		attendu  int
	}{
		"illimitée":        {nil, 0},
		"reste 4,5 jours":  {dans(4.5), 5},
		"reste 12 jours":   {dans(12), 15},
		"reste 29,9 jours": {dans(29.9), 30},
	}
	for nom, c := range cas {
		if got := DureeProposee(models.Note{ExpireLe: c.expireLe}, maintenant); got != c.attendu {
			t.Errorf("%s : %d, attendu %d", nom, got, c.attendu)
		}
	}
}

// Parcours complet avec un vrai fichier : création, modification, expiration, nettoyage.
func TestCycleDeVieDesNotes(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	CreerNote("Qui a fini le lait ?", "R.", 5)
	CreerNote("Pour toujours", "A.", 0)

	// On glisse à la main une note expirée depuis hier.
	hier := time.Now().Add(-24 * time.Hour)
	storage.Notes.Modifier(func(notes *[]models.Note) error {
		*notes = append(*notes, models.Note{ID: "vieille", Texte: "x", Signature: "x", CreeLe: hier.Add(-time.Hour), ExpireLe: &hier})
		return nil
	})

	notes, _ := ListerNotes()
	if len(notes) != 2 {
		t.Fatalf("%d notes visibles, attendu 2 (l'expirée doit être filtrée)", len(notes))
	}
	if err := ModifierNote("vieille", "y", "y", 5); !errors.Is(err, ErrNoteIntrouvable) {
		t.Errorf("modifier une note expirée : %v, attendu ErrNoteIntrouvable", err)
	}
	if err := ModifierNote(notes[0].ID, "Modifié", "R.", 0); err != nil {
		t.Fatal(err)
	}
	if n, _ := TrouverNote(notes[0].ID); n.Texte != "Modifié" || n.ExpireLe != nil {
		t.Errorf("modification non enregistrée : %+v", n)
	}

	supprimees, err := NettoyerNotes()
	if err != nil || supprimees != 1 {
		t.Errorf("nettoyage : %d supprimée(s), erreur %v", supprimees, err)
	}
	brutes, _ := storage.Notes.Lire()
	if len(brutes) != 2 {
		t.Errorf("%d notes dans le fichier après nettoyage, attendu 2", len(brutes))
	}

	SupprimerNote(notes[1].ID)
	if _, err := TrouverNote(notes[1].ID); !errors.Is(err, ErrNoteIntrouvable) {
		t.Error("la note supprimée est encore là")
	}
}
