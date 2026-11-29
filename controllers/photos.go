package controllers

import (
	"errors"
	"fmt"
	"log"
	"mime/multipart"
	"net/http"
	"strings"

	"flut-display/services"
	"flut-display/storage"
)

const (
	tailleMaxPhoto    = 15 << 20 // 15 Mo par photo
	maxPhotosParEnvoi = 10
)

// AjouterPhotos reçoit une ou plusieurs photos envoyées depuis un téléphone (formulaire multipart).
// Les photos valides sont gardées même si d'autres sont refusées ; on dit lesquelles.
func AjouterPhotos(w http.ResponseWriter, r *http.Request) {
	// Limite de la requête entière : 10 photos de 15 Mo (+ 1 Mo pour le reste du formulaire).
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotosParEnvoi*tailleMaxPhoto+1<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		erreurPhotos(w, r, fmt.Sprintf("Envoi trop lourd ou invalide (%d photos de 15 Mo maximum par envoi).", maxPhotosParEnvoi))
		return
	}
	defer r.MultipartForm.RemoveAll() // supprime les fichiers temporaires de Go

	fichiers := r.MultipartForm.File["photos"]
	switch {
	case len(fichiers) == 0:
		erreurPhotos(w, r, "Choisis au moins une photo.")
		return
	case len(fichiers) > maxPhotosParEnvoi:
		erreurPhotos(w, r, fmt.Sprintf("%d photos maximum par envoi.", maxPhotosParEnvoi))
		return
	}

	var refusees []string
	for _, fichier := range fichiers {
		err := enregistrerPhoto(fichier)
		var saisie services.ErreurSaisie
		switch {
		case errors.As(err, &saisie):
			refusees = append(refusees, fichier.Filename+" : "+saisie.Message)
		case err != nil:
			log.Println("photo :", err)
			ErreurServeur(w, r)
			return
		}
	}
	if len(refusees) > 0 {
		erreurPhotos(w, r, fmt.Sprintf("%d photo(s) ajoutée(s). Refusée(s) : %s.",
			len(fichiers)-len(refusees), strings.Join(refusees, " ; ")))
		return
	}
	http.Redirect(w, r, "/parametres#photos", http.StatusSeeOther)
}

func enregistrerPhoto(fichier *multipart.FileHeader) error {
	if fichier.Size > tailleMaxPhoto {
		return services.ErreurSaisie{Message: "plus de 15 Mo"}
	}
	contenu, err := fichier.Open()
	if err != nil {
		return err
	}
	defer contenu.Close()
	_, err = services.EnregistrerPhoto(contenu)
	return err
}

func erreurPhotos(w http.ResponseWriter, r *http.Request, message string) {
	reglages, err := storage.Settings.Lire()
	if !echec(w, r, err) {
		afficherErreur(w, "photos", message, reglages)
	}
}

func SupprimerPhoto(w http.ResponseWriter, r *http.Request) {
	if echec(w, r, services.SupprimerPhoto(r.PathValue("nom"))) {
		return
	}
	http.Redirect(w, r, "/parametres#photos", http.StatusSeeOther)
}

// Photo sert une photo. Les noms sont aléatoires et ne changent jamais : le navigateur
// peut la garder en cache pour toujours (moins de travail pour le Raspberry).
func Photo(w http.ResponseWriter, r *http.Request) {
	chemin, err := services.CheminPhoto(r.PathValue("nom"))
	if echec(w, r, err) {
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeFile(w, r, chemin)
}

// ListePhotos (GET /photos.json) : ce dont le diaporama a besoin, relu toutes les 5 min.
func ListePhotos(w http.ResponseWriter, r *http.Request) {
	reglages, err := storage.Settings.Lire()
	if err != nil {
		log.Println(err)
		repondreJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur du serveur."})
		return
	}
	noms, err := services.ListerPhotos()
	if err != nil {
		log.Println(err)
		repondreJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur du serveur."})
		return
	}
	adresses := make([]string, len(noms)) // [] et pas null en JSON s'il n'y a aucune photo
	for i, nom := range noms {
		adresses[i] = "/photos/" + nom
	}
	repondreJSON(w, http.StatusOK, map[string]any{
		"actif":         reglages.Affichage == "diaporama",
		"intervalleSec": reglages.DiaporamaIntervalleSec,
		"photos":        adresses,
	})
}
