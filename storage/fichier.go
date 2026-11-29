package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Fichier est un fichier JSON protégé par un verrou.
// Il ne faut créer qu'un seul Fichier par chemin (voir donnees.go).
type Fichier[T any] struct {
	chemin string
	defaut T // valeur écrite si le fichier n'existe pas encore
	mu     sync.Mutex
}

func Nouveau[T any](chemin string, defaut T) *Fichier[T] {
	return &Fichier[T]{chemin: chemin, defaut: defaut}
}

// Lire renvoie le contenu du fichier (et le crée avec la valeur par défaut s'il manque).
func (f *Fichier[T]) Lire() (T, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lire()
}

// Ecrire remplace tout le contenu du fichier.
func (f *Fichier[T]) Ecrire(valeur T) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ecrire(valeur)
}

// Modifier lit, applique la fonction, puis réécrit, sans qu'une autre requête
// puisse modifier le fichier entre-temps. Si la fonction renvoie une erreur, rien n'est écrit.
func (f *Fichier[T]) Modifier(modif func(*T) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	valeur, err := f.lire()
	if err != nil {
		return err
	}
	if err := modif(&valeur); err != nil {
		return err
	}
	return f.ecrire(valeur)
}

func (f *Fichier[T]) lire() (T, error) {
	var valeur T
	donnees, err := os.ReadFile(f.chemin)
	if errors.Is(err, fs.ErrNotExist) {
		if err = f.ecrire(f.defaut); err == nil {
			donnees, err = os.ReadFile(f.chemin)
		}
	}
	if err != nil {
		return valeur, err
	}
	if err := json.Unmarshal(donnees, &valeur); err != nil {
		return valeur, fmt.Errorf("%s illisible : %w", f.chemin, err)
	}
	return valeur, nil
}

// ecrire passe par un fichier temporaire puis un renommage :
// si le courant coupe, on garde soit l'ancien fichier, soit le nouveau, jamais un fichier à moitié écrit.
func (f *Fichier[T]) ecrire(valeur T) error {
	donnees, err := json.MarshalIndent(valeur, "", "  ")
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(f.chemin), filepath.Base(f.chemin)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // ne fait rien si le renommage a réussi

	if _, err := tmp.Write(donnees); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), f.chemin)
}
