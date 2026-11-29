package storage

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

type compteur struct {
	N     int      `json:"n"`
	Liste []string `json:"liste"`
}

func TestCreationAvecValeurParDefaut(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "test.json")
	f := Nouveau(chemin, compteur{N: 7})

	valeur, err := f.Lire()
	if err != nil {
		t.Fatal(err)
	}
	if valeur.N != 7 {
		t.Errorf("N = %d, attendu 7", valeur.N)
	}
	if _, err := os.Stat(chemin); err != nil {
		t.Errorf("le fichier aurait dû être créé : %v", err)
	}
}

func TestEcritureRelecture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "test.json")
	if err := Nouveau(chemin, compteur{}).Ecrire(compteur{N: 3, Liste: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}

	// Un nouveau Fichier (comme après un redémarrage) relit bien la même chose.
	valeur, err := Nouveau(chemin, compteur{}).Lire()
	if err != nil {
		t.Fatal(err)
	}
	if valeur.N != 3 || len(valeur.Liste) != 2 {
		t.Errorf("relu %+v", valeur)
	}
}

func TestFichierCorrompu(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "test.json")
	os.WriteFile(chemin, []byte("{pas du json"), 0o644)

	if _, err := Nouveau(chemin, compteur{}).Lire(); err == nil {
		t.Error("une erreur était attendue pour un fichier corrompu")
	}
}

func TestEcrituresConcurrentes(t *testing.T) {
	dossier := t.TempDir()
	f := Nouveau(filepath.Join(dossier, "test.json"), compteur{})

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := f.Modifier(func(c *compteur) error {
				c.N++
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()

	valeur, _ := f.Lire()
	if valeur.N != 100 {
		t.Errorf("N = %d, attendu 100 (des écritures se sont perdues)", valeur.N)
	}

	// Aucun fichier temporaire ne doit traîner.
	fichiers, _ := os.ReadDir(dossier)
	if len(fichiers) != 1 {
		t.Errorf("%d fichiers dans le dossier, attendu 1", len(fichiers))
	}
}
