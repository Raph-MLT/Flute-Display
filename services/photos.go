package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"

	"flut-display/storage"
)

var ErrPhotoIntrouvable = fmt.Errorf("photo %w", ErrIntrouvable)

// Formats acceptés, reconnus d'après le contenu du fichier (pas d'après son nom).
var extensionsPhotos = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Nos photos s'appellent toujours <12 caractères hexa>.<jpg|png|webp>.
// Un nom qui vient de l'URL est refusé s'il n'a pas exactement cette forme :
// donc jamais de « / », de « \ » ni de « .. », impossible de sortir du dossier photos.
var nomPhotoValide = regexp.MustCompile(`^[0-9a-f]{12}\.(jpg|png|webp)$`)

func CheminPhoto(nom string) (string, error) {
	if !nomPhotoValide.MatchString(nom) {
		return "", ErrPhotoIntrouvable
	}
	return filepath.Join(storage.DossierPhotos, nom), nil
}

// ListerPhotos renvoie les noms des photos, les plus récentes d'abord.
func ListerPhotos() ([]string, error) {
	entrees, err := os.ReadDir(storage.DossierPhotos)
	if err != nil {
		return nil, err
	}
	type photo struct {
		nom  string
		date int64
	}
	var photos []photo
	for _, e := range entrees {
		info, err := e.Info()
		if err != nil || !nomPhotoValide.MatchString(e.Name()) {
			continue // fichier temporaire, ou autre chose qui n'est pas une de nos photos
		}
		photos = append(photos, photo{e.Name(), info.ModTime().UnixNano()})
	}
	sort.Slice(photos, func(i, j int) bool { return photos[i].date > photos[j].date })

	noms := make([]string, len(photos))
	for i, p := range photos {
		noms[i] = p.nom
	}
	return noms, nil
}

// EnregistrerPhoto vérifie le format puis enregistre la photo sous un nom aléatoire.
// Écriture dans un fichier temporaire puis renommage, comme pour les JSON.
func EnregistrerPhoto(contenu io.Reader) (string, error) {
	debut := make([]byte, 512) // http.DetectContentType n'a besoin que des 512 premiers octets
	n, err := io.ReadFull(contenu, debut)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return "", err
	}
	extension, ok := extensionsPhotos[http.DetectContentType(debut[:n])]
	if !ok {
		return "", ErreurSaisie{"format non accepté (JPEG, PNG ou WebP uniquement)"}
	}

	nom := storage.NouvelID() + extension
	tmp, err := os.CreateTemp(storage.DossierPhotos, "envoi-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // ne fait rien si le renommage a réussi

	// On réécrit le début déjà lu, puis le reste du fichier.
	if _, err := io.Copy(tmp, io.MultiReader(bytes.NewReader(debut[:n]), contenu)); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return nom, os.Rename(tmp.Name(), filepath.Join(storage.DossierPhotos, nom))
}

// SupprimerPhoto ne renvoie pas d'erreur si la photo n'existe déjà plus (double appui).
func SupprimerPhoto(nom string) error {
	chemin, err := CheminPhoto(nom)
	if err != nil {
		return err
	}
	if err := os.Remove(chemin); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
