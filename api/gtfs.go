package api

import (
	"archive/zip"
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// URLGTFS : ressource « Référentiel complet (tous les réseaux) » du jeu de données
// « Réseaux urbains de la Métropole Aix-Marseille-Provence » sur transport.data.gouv.fr.
// La clé est publique (elle est donnée sur la page du jeu de données).
// Ce fichier contient la RTM, lecar (ligne 50) et les TER de la région.
const URLGTFS = "https://app.mecatran.com/utw/ws/gtfsfeed/static/mamp?apiKey=60327e505a214c77303f52206f11483069257343"

// L'archive fait environ 35 Mo : on laisse plus de temps que pour les autres API.
var clientLent = &http.Client{Timeout: 5 * time.Minute}

var ErrFichierAbsent = errors.New("fichier absent de l'archive GTFS")

// TelechargerGTFS télécharge l'archive dans un fichier temporaire, vérifie que c'est bien
// un zip lisible, puis remplace l'ancienne : en cas de problème, on garde l'ancienne archive.
func TelechargerGTFS(chemin string) error {
	resp, err := requete(clientLent, URLGTFS)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	tmp, err := os.CreateTemp(filepath.Dir(chemin), "gtfs-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // ne fait rien si le renommage a réussi
	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	z, err := zip.OpenReader(tmp.Name())
	if err != nil {
		return fmt.Errorf("archive GTFS invalide : %w", err)
	}
	z.Close()
	return os.Rename(tmp.Name(), chemin)
}

type ArchiveGTFS struct {
	*zip.ReadCloser
}

func OuvrirGTFS(chemin string) (*ArchiveGTFS, error) {
	z, err := zip.OpenReader(chemin)
	if err != nil {
		return nil, err
	}
	return &ArchiveGTFS{z}, nil
}

// Parcourir lit un fichier CSV de l'archive ligne par ligne, sans tout charger en mémoire
// (stop_times.txt fait plus de 250 Mo), et appelle f pour chaque ligne.
// Dans f, val("stop_id") renvoie la valeur d'une colonne ("" si la colonne n'existe pas).
func (a *ArchiveGTFS) Parcourir(nom string, f func(val func(colonne string) string)) error {
	fichier, err := a.Open(nom)
	if errors.Is(err, fs.ErrNotExist) {
		return ErrFichierAbsent
	}
	if err != nil {
		return err
	}
	defer fichier.Close()

	lecteur := csv.NewReader(bufio.NewReader(fichier))
	lecteur.ReuseRecord = true // réutilise le même tableau à chaque ligne (moins de travail pour le ramasse-miettes)
	lecteur.FieldsPerRecord = -1
	entete, err := lecteur.Read()
	if err != nil {
		return fmt.Errorf("%s : %w", nom, err)
	}
	colonnes := map[string]int{}
	for i, c := range entete {
		colonnes[strings.TrimPrefix(strings.TrimSpace(c), "\ufeff")] = i // \ufeff : marque BOM en début de fichier
	}

	for {
		ligne, err := lecteur.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s : %w", nom, err)
		}
		f(func(colonne string) string {
			if i, ok := colonnes[colonne]; ok && i < len(ligne) {
				return ligne[i]
			}
			return ""
		})
	}
}
