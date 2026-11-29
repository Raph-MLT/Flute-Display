package services

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"

	"flut-display/storage"
)

func TestCheminPhoto(t *testing.T) {
	storage.DossierPhotos = "photos"
	if _, err := CheminPhoto("0a1b2c3d4e5f.jpg"); err != nil {
		t.Errorf("nom valide refusé : %v", err)
	}
	for _, nom := range []string{"", "../settings.json", "..", "a/b.jpg", `a\b.jpg`, "0a1b2c3d4e5f.gif", "0A1B2C3D4E5F.jpg", "0a1b2c3d4e5f.jpg/.."} {
		if _, err := CheminPhoto(nom); !errors.Is(err, ErrIntrouvable) {
			t.Errorf("%q aurait dû être refusé", nom)
		}
	}
}

func TestEnregistrerEtSupprimerPhotos(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}

	// Une vraie petite image PNG.
	var pngValide bytes.Buffer
	png.Encode(&pngValide, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	nomPNG, err := EnregistrerPhoto(&pngValide)
	if err != nil || !strings.HasSuffix(nomPNG, ".png") {
		t.Fatalf("PNG : %q, %v", nomPNG, err)
	}

	// Début d'un fichier WebP (reconnu d'après son contenu, pas son nom).
	nomWebP, err := EnregistrerPhoto(strings.NewReader("RIFF\x24\x00\x00\x00WEBPVP8 \x18\x00\x00\x00"))
	if err != nil || !strings.HasSuffix(nomWebP, ".webp") {
		t.Errorf("WebP : %q, %v", nomWebP, err)
	}

	// Un texte ou un PDF renommés en .jpg sont refusés.
	var saisie ErreurSaisie
	for _, faux := range []string{"bonjour, je suis un texte", "%PDF-1.7 ...", ""} {
		if _, err := EnregistrerPhoto(strings.NewReader(faux)); !errors.As(err, &saisie) {
			t.Errorf("%q : %v, attendu une ErreurSaisie", faux, err)
		}
	}

	photos, _ := ListerPhotos()
	if len(photos) != 2 {
		t.Fatalf("photos : %v (aucun fichier temporaire ne doit rester)", photos)
	}

	SupprimerPhoto(nomPNG)
	if err := SupprimerPhoto(nomPNG); err != nil {
		t.Errorf("double suppression : %v", err)
	}
	if err := SupprimerPhoto("../settings.json"); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("supprimer hors du dossier : %v", err)
	}
	if photos, _ = ListerPhotos(); len(photos) != 1 || photos[0] != nomWebP {
		t.Errorf("après suppression : %v", photos)
	}
}
