package helpers

import (
	"bytes"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
)

var templates *template.Template

// LoadTemplates lit les templates embarqués dans le binaire (voir main.go).
func LoadTemplates(fichiers fs.FS) {
	funcs := template.FuncMap{
		"frDate":       FrDate,
		"temp":         Temp,
		"weatherLabel": WeatherLabel,
		"weatherIcon":  WeatherIcon,
		"ilYA":         IlYA,
		"duree":        Duree,
		"dans":         Dans,
		"join":         strings.Join,
		"list":         func(valeurs ...int) []int { return valeurs }, // {{range list 5 10 15}}
	}
	templates = template.Must(template.New("").Funcs(funcs).ParseFS(fichiers, "templates/*.html"))
}

// Render exécute le template dans un buffer d'abord : si ça plante à mi-chemin,
// on peut encore renvoyer une erreur 500 propre au lieu d'une page coupée.
func Render(w http.ResponseWriter, status int, name string, data any) {
	var buf bytes.Buffer
	err := templates.ExecuteTemplate(&buf, name, data)
	if err != nil {
		log.Println(err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	buf.WriteTo(w)
}

const tailleMaxFormulaire = 64 << 10 // 64 Ko

// LireFormulaire limite la taille de la requête puis lit les champs du formulaire.
// Si ça échoue, la page d'erreur est déjà envoyée et la fonction renvoie false.
func LireFormulaire(w http.ResponseWriter, r *http.Request) bool {
	r.Body = http.MaxBytesReader(w, r.Body, tailleMaxFormulaire)
	if err := r.ParseForm(); err != nil {
		Render(w, http.StatusBadRequest, "erreur.html", "Formulaire invalide ou trop long.")
		return false
	}
	return true
}
