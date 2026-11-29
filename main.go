package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"flut-display/helpers"
	"flut-display/routes"
	"flut-display/services"
	"flut-display/storage"
)

// Les templates et les assets sont embarqués dans le binaire :
// un seul fichier à copier sur le serveur. (Il faut relancer le serveur après une modif.)
//
//go:embed templates assets
var contenu embed.FS

func main() {
	port := envOuDefaut("FLUT_PORT", "8080")
	dossier := envOuDefaut("FLUT_DATA", "./data")

	if err := storage.Init(dossier); err != nil {
		log.Fatal("impossible de préparer le dossier de données : ", err)
	}
	services.DemarrerNettoyageNotes()
	services.DemarrerTransports()
	helpers.LoadTemplates(contenu)
	assets, err := fs.Sub(contenu, "assets")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Flut Display lancé sur http://localhost:%s (données dans %s)", port, dossier)
	log.Fatal(http.ListenAndServe(":"+port, routes.New(assets)))
}

func envOuDefaut(nom, defaut string) string {
	if valeur := os.Getenv(nom); valeur != "" {
		return valeur
	}
	return defaut
}
