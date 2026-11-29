package routes

import (
	"io/fs"
	"log"
	"net/http"

	"flut-display/controllers"
)

func New(assets fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", controllers.Accueil)
	mux.HandleFunc("GET /partials/meteo", controllers.PartialMeteo)
	mux.HandleFunc("GET /partials/notes", controllers.PartialNotes)
	mux.HandleFunc("GET /partials/transports", controllers.PartialTransports)

	mux.HandleFunc("GET /api/pomodoro", controllers.Pomodoro)
	mux.HandleFunc("POST /api/pomodoro/{action}", controllers.ActionPomodoro)

	mux.HandleFunc("GET /notes/nouvelle", controllers.NouvelleNote)
	mux.HandleFunc("POST /notes", controllers.CreerNote)
	mux.HandleFunc("GET /notes/{id}/modifier", controllers.FormulaireModifierNote)
	mux.HandleFunc("POST /notes/{id}/modifier", controllers.ModifierNote)
	mux.HandleFunc("POST /notes/{id}/supprimer", controllers.SupprimerNote)

	mux.HandleFunc("GET /sport", controllers.SportColocs)
	mux.HandleFunc("GET /sport/{colocId}", controllers.SportColoc)
	mux.HandleFunc("POST /sport/{colocId}/temps", controllers.ModifierTemps)
	mux.HandleFunc("POST /sport/{colocId}/categories", controllers.CreerCategorie)
	mux.HandleFunc("GET /sport/{colocId}/categories/{catId}", controllers.Categorie)
	mux.HandleFunc("POST /sport/{colocId}/categories/{catId}/modifier", controllers.RenommerCategorie)
	mux.HandleFunc("POST /sport/{colocId}/categories/{catId}/supprimer", controllers.SupprimerCategorie)
	mux.HandleFunc("GET /sport/{colocId}/categories/{catId}/programmes/nouveau", controllers.NouveauProgramme)
	mux.HandleFunc("POST /sport/{colocId}/categories/{catId}/programmes", controllers.CreerProgramme)
	mux.HandleFunc("GET /sport/{colocId}/programmes/{progId}", controllers.Programme)
	mux.HandleFunc("GET /sport/{colocId}/programmes/{progId}/modifier", controllers.FormulaireModifierProgramme)
	mux.HandleFunc("POST /sport/{colocId}/programmes/{progId}/modifier", controllers.ModifierProgramme)
	mux.HandleFunc("POST /sport/{colocId}/programmes/{progId}/supprimer", controllers.SupprimerProgramme)
	mux.HandleFunc("GET /sport/{colocId}/programmes/{progId}/seance", controllers.Seance)
	mux.HandleFunc("POST /api/seances", controllers.CreerSeance)
	mux.HandleFunc("GET /sport/{colocId}/historique", controllers.Historique)
	mux.HandleFunc("POST /sport/{colocId}/seances/{id}/supprimer", controllers.SupprimerSeance)

	mux.HandleFunc("GET /parametres", controllers.Parametres)
	mux.HandleFunc("POST /parametres/colocs", controllers.AjouterColoc)
	mux.HandleFunc("POST /parametres/colocs/{id}/modifier", controllers.RenommerColoc)
	mux.HandleFunc("POST /parametres/colocs/{id}/supprimer", controllers.SupprimerColoc)
	mux.HandleFunc("POST /parametres/affichage", controllers.ModifierAffichage)
	mux.HandleFunc("POST /parametres/wifi", controllers.ModifierWifi)
	mux.HandleFunc("POST /parametres/timers", controllers.ModifierTimers)
	mux.HandleFunc("POST /parametres/meteo", controllers.ModifierMeteo)
	mux.HandleFunc("GET /qrcode-wifi.png", controllers.QRCodeWifi)
	mux.HandleFunc("POST /parametres/photos", controllers.AjouterPhotos)
	mux.HandleFunc("POST /parametres/photos/{nom}/supprimer", controllers.SupprimerPhoto)
	mux.HandleFunc("GET /photos/{nom}", controllers.Photo)
	mux.HandleFunc("GET /photos.json", controllers.ListePhotos)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(assets)))
	mux.HandleFunc("/", controllers.NotFound)
	return journal(mux)
}

// statut retient le code HTTP envoyé, pour pouvoir le loguer.
type statut struct {
	http.ResponseWriter
	code int
}

func (s *statut) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

// journal logue les requêtes en erreur et transforme un plantage (panic) en page 500.
func journal(suivant http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := &statut{ResponseWriter: w, code: http.StatusOK}
		defer func() {
			if err := recover(); err != nil {
				log.Printf("plantage sur %s %s : %v", r.Method, r.URL.Path, err)
				controllers.ErreurServeur(s, r)
			}
			if s.code >= 400 {
				log.Printf("%d %s %s", s.code, r.Method, r.URL.Path)
			}
		}()
		suivant.ServeHTTP(s, r)
	})
}
