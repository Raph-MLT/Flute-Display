package helpers

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"flut-display/models"
)

// Vérifie que les templates s'exécutent sans erreur (une faute de nom de champ
// ne se voit qu'à l'exécution, pas à la compilation).
func TestRendu(t *testing.T) {
	LoadTemplates(os.DirFS(".."))

	meteo := &models.Meteo{
		Lieu:       "Marseille",
		Actuel:     models.Current{Temperature: 14.2, WeatherCode: 0, EstJour: 0},
		Aujourdhui: models.Day{Min: 9.5, Max: 17},
		Jours:      []models.Day{{Date: time.Now(), Min: 8, Max: 16, Code: 61}},
	}
	notes := &models.BlocNotes{
		Notes:  []models.Note{{ID: "x9", Texte: "Qui a fini le lait ?", Signature: "R.", CreeLe: time.Now()}},
		Autres: 3,
	}

	programme := models.Programme{ID: "p1", Nom: "Pecs lourd", Repos: 90, Exercices: []models.Exercice{
		{Nom: "Pompes", Series: 4, Reps: 12}, {Nom: "Dips", Series: 3, Reps: 10},
	}}
	categorie := models.Categorie{ID: "c1", Nom: "Pecs", Programmes: []models.Programme{programme}}
	sport := models.PageSport{
		Coloc:       models.Coloc{ID: "a1", Nom: "Raphaël"},
		Donnees:     models.ProgrammesColoc{TempsPredefinis: []int{60, 90, 120}, Categories: []models.Categorie{categorie}},
		Categorie:   categorie,
		Programme:   programme,
		PasSecondes: 15,
	}
	sportErreur := sport
	sportErreur.Erreur = "Exercice 2 : le nom est obligatoire."
	historique := sport
	debut := time.Date(2026, 11, 28, 18, 0, 0, 0, time.Local)
	historique.Seances = []models.Seance{{
		ID: "s1", ProgrammeNom: "Pecs lourd", CategorieNom: "Pecs",
		Debut: debut, Fin: debut.Add(42 * time.Minute),
		Exercices: []models.ExerciceFait{{Nom: "Pompes", SeriesPrevues: 4, SeriesFaites: 4}, {Nom: "Dips", SeriesPrevues: 3, SeriesFaites: 2}},
	}}

	cas := []struct {
		nom      string
		template string
		data     any
		attendus []string
	}{
		{"accueil complet", "accueil.html",
			models.PageAccueil{Maintenant: time.Now(), Meteo: meteo, Notes: notes},
			[]string{"14,2 °C", "max 17,0 °C", `class="ciel degage nuit"`, `id="onglet-pomodoro"`, "Qui a fini le lait ?", "/notes/x9/modifier", "+ 3 autres",
				`id="pomodoro-principal"`, "/static/js/minuteur.js", "/static/js/pomodoro.js",
				`id="diaporama"`, "/static/js/diaporama.js"}},
		{"accueil, tout en panne", "accueil.html",
			models.PageAccueil{Maintenant: time.Now()},
			[]string{"Météo indisponible", "Post-it indisponibles"}},
		{"formulaire de modification avec erreur", "note-form.html",
			models.PageNote{ID: "x9", Erreur: "Le message est obligatoire.", DureeJours: 15},
			[]string{"Le message est obligatoire.", `action="/notes/x9/modifier"`, `value="15" selected`}},
		{"paramètres avec une apostrophe dans un prénom", "parametres.html",
			models.PageParametres{
				Settings: models.Settings{Colocs: []models.Coloc{{ID: "a1", Nom: "N'Golo"}}},
				Erreurs:  map[string]string{"colocs": "« Léa » existe déjà."},
			},
			[]string{"/parametres/colocs/a1/modifier", "« Léa » existe déjà.", `+ &#34;N&#39;Golo&#34; +`}},
		{"paramètres : toutes les sections, erreur Wi-Fi, QR code", "parametres.html",
			models.PageParametres{
				Settings: models.Settings{
					Affichage: "diaporama", DiaporamaIntervalleSec: 8,
					Wifi:     models.Wifi{SSID: "Coloc", MotDePasse: "1234", Securite: "WPA"},
					Timer:    models.Timer{PasSecondes: 30},
					Pomodoro: models.PomodoroReglages{TravailMin: 25, PauseMin: 5, GrandePauseMin: 15, CyclesAvantGrandePause: 4},
					Meteo:    models.MeteoReglages{NomLieu: "Marseille", Latitude: 43.304, Longitude: 5.399},
				},
				Erreurs: map[string]string{"wifi": "Un mot de passe WPA fait entre 8 et 63 caractères."},
			},
			[]string{`value="diaporama" selected`, `value="Coloc"`, "Un mot de passe WPA fait entre 8 et 63 caractères.",
				`src="/qrcode-wifi.png"`, `value="30" selected`, `value="43.304"`}},
		{"paramètres : photos", "parametres.html",
			models.PageParametres{Photos: []string{"0a1b2c3d4e5f.jpg"}},
			[]string{`src="/photos/0a1b2c3d4e5f.jpg"`, "/parametres/photos/0a1b2c3d4e5f.jpg/supprimer", `enctype="multipart/form-data"`}},
		{"paramètres : diaporama sans photo", "parametres.html",
			models.PageParametres{Settings: models.Settings{Affichage: "diaporama"}},
			[]string{"il n'y a aucune photo"}},
		{"accueil : transports", "accueil.html",
			models.PageAccueil{Maintenant: time.Now(), Transports: &models.BlocTransports{Groupes: []models.GroupeDeparts{
				{Mode: "Train", Symbole: "🚆", Ligne: "TER", Classe: "ter", Titre: "Saint-Charles → Miramas", Departs: []models.Depart{{
					Prevu: time.Now().Add(10 * time.Minute), Reel: time.Now().Add(13 * time.Minute), TempsReel: true,
					Destination: "Avignon Centre", Dessert: []string{"Saint-Chamas", "Miramas"},
				}}},
				{Mode: "Bus", Symbole: "🚌", Ligne: "50", Classe: "car", Titre: "Saint-Charles → Aix-en-Provence"},
			}}},
			[]string{"&#43;3 min", "temps réel", "→ Avignon Centre · dessert Saint-Chamas, Miramas", "dans 12 min", "Aucun départ prévu", `class="pastille ter"`, "</span>Train<", "</span>Bus<"}},
		{"accueil : horaires pas encore chargés", "accueil.html",
			models.PageAccueil{Maintenant: time.Now()},
			[]string{"Horaires indisponibles"}},
		{"accueil avec QR code Wi-Fi", "accueil.html",
			models.PageAccueil{Maintenant: time.Now(), Wifi: models.Wifi{SSID: "Coloc"}},
			[]string{`id="qr-ouvrir"`, "Wi-Fi invités", "<strong>Coloc</strong>"}},
		{"sport : page du coloc", "sport-coloc.html", sport,
			[]string{"/sport/a1/categories/c1", "1 programme<", `value="60 90 `}},
		{"sport : page catégorie", "sport-categorie.html", sport,
			[]string{"/sport/a1/programmes/p1", "2 exercices · repos 90 s", "/sport/a1/categories/c1/programmes/nouveau"}},
		{"sport : page programme", "sport-programme.html", sport,
			[]string{"Pompes", "4 × 12", "/sport/a1/programmes/p1/seance"}},
		{"sport : formulaire de modification avec erreur", "sport-programme-form.html", sportErreur,
			[]string{"Exercice 2 : le nom est obligatoire.", `action="/sport/a1/programmes/p1/modifier"`, `value="Dips"`, `id="modele-exercice"`}},
		{"sport : mode séance (programme en JSON)", "sport-seance.html", sport,
			[]string{`data-coloc="a1"`, `"nom":"Pompes"`, `"series":4`, `"reps":12`,
				`data-pas="15"`, "+15 s", `data-secondes="90"`, "/static/js/minuteur.js"}},
		{"sport : historique", "sport-historique.html", historique,
			[]string{"sam. 28 nov. à 18:00", "42 min", "6 / 7 séries", "/sport/a1/seances/s1/supprimer"}},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			w := httptest.NewRecorder()
			Render(w, 200, c.template, c.data)
			if w.Code != 200 {
				t.Fatalf("code %d : %s", w.Code, w.Body.String())
			}
			for _, attendu := range c.attendus {
				if !strings.Contains(w.Body.String(), attendu) {
					t.Errorf("la page ne contient pas %q", attendu)
				}
			}
		})
	}
}
