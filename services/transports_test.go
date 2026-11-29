package services

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"google.golang.org/protobuf/proto"

	"flut-display/models"
)

// Le GTFS de test (testdata/gtfs) : vendredi 4 décembre 2026 est un jour de semaine (service SEM)
// et un jour « férié » (FERIE ajouté par calendar_dates) ; SEM est retiré le 25 décembre.
//   - M1 : m1-a passe à Cinq Avenues à 08:10 (→ La Fourragère), m1-b à 08:15 (→ La Rose),
//     m1-nuit à 24:30 (donc 00:30 le lendemain).
//   - TER : ter-1 (08:30, dessert Istres et Miramas), ter-2 (08:40, va à Toulon : ignoré),
//     ter-3 (dimanche 08:50), ter-ferie (09:00 le 4 déc.), ter-retour (arrive à Marseille : ignoré).

func chargerGTFSTest(t *testing.T) *DonneesGTFS {
	t.Helper()
	chemin := filepath.Join(t.TempDir(), "test.zip")
	fichier, _ := os.Create(chemin)
	z := zip.NewWriter(fichier)
	entrees, _ := os.ReadDir("testdata/gtfs")
	for _, e := range entrees {
		contenu, _ := os.ReadFile(filepath.Join("testdata/gtfs", e.Name()))
		w, _ := z.Create(e.Name())
		w.Write(contenu)
	}
	z.Close()
	fichier.Close()

	d, err := ChargerGTFS(chemin)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func heureParis(jour, h, m int) time.Time {
	return time.Date(2026, 12, jour, h, m, 0, 0, paris)
}

// resume : titre du groupe → heures des départs (« 08:10 », avec « +3 min » ou « supprimé » si besoin).
func resume(bloc models.BlocTransports) map[string][]string {
	r := map[string][]string{}
	for _, g := range bloc.Groupes {
		r[g.Titre] = []string{}
		for _, d := range g.Departs {
			texte := d.Reel.Format("15:04")
			if s := d.Statut(); s != "" {
				texte += " " + s
			}
			r[g.Titre] = append(r[g.Titre], texte)
		}
	}
	return r
}

const (
	versFourragere = "Cinq Avenues → La Fourragère"
	versRose       = "Cinq Avenues → La Rose"
	car50          = "Saint-Charles → Aix-en-Provence"
	ter            = "Saint-Charles → Saint-Chamas, Istres, Miramas"
)

func verifier(t *testing.T, bloc models.BlocTransports, titre string, attendu ...string) {
	t.Helper()
	if attendu == nil {
		attendu = []string{}
	}
	if obtenu := resume(bloc)[titre]; !slices.Equal(obtenu, attendu) {
		t.Errorf("%s : %v, attendu %v", titre, obtenu, attendu)
	}
}

func TestServicesActifs(t *testing.T) {
	d := chargerGTFSTest(t)
	cas := []struct {
		service string
		jour    int
		attendu bool
	}{
		{"SEM", 4, true},   // vendredi
		{"SEM", 5, false},  // samedi
		{"SEM", 25, false}, // Noël : retiré par calendar_dates
		{"DIM", 6, true},   // dimanche
		{"DIM", 4, false},
		{"FERIE", 4, true}, // ajouté par calendar_dates uniquement ce jour-là
		{"FERIE", 11, false},
		{"INCONNU", 4, false},
	}
	for _, c := range cas {
		if got := d.actif(c.service, heureParis(c.jour, 0, 0)); got != c.attendu {
			t.Errorf("%s le %d déc. : %v, attendu %v", c.service, c.jour, got, c.attendu)
		}
	}
}

func TestProchainsDeparts(t *testing.T) {
	d := chargerGTFSTest(t)
	bloc := ProchainsDeparts(d, nil, heureParis(4, 8, 5))

	if len(bloc.Groupes) != 4 {
		t.Fatalf("groupes : %v", resume(bloc))
	}
	// Les 2 directions du M1 partagent la colonne « Métro ».
	if modes := bloc.ParMode(); len(modes) != 3 || len(modes[0].Groupes) != 2 || modes[0].Nom != "Métro" {
		t.Errorf("colonnes par mode : %+v", modes)
	}
	verifier(t, bloc, versFourragere, "08:10", "00:30") // 00:30 = trajet de 24:30 du vendredi
	verifier(t, bloc, versRose, "08:15")
	verifier(t, bloc, car50) // ligne absente du GTFS de test : groupe vide, pas d'erreur
	verifier(t, bloc, ter, "08:30", "09:00")

	// Le TER garde sa destination et les gares desservies.
	tr := bloc.Groupes[3].Departs[0]
	if tr.Destination != "Miramas" || !slices.Equal(tr.Dessert, []string{"Istres", "Miramas"}) || tr.TempsReel {
		t.Errorf("ter-1 : %+v", tr)
	}
}

func TestHeuresApresMinuit(t *testing.T) {
	d := chargerGTFSTest(t)
	// Samedi 00:20 : le métro de 24:30 appartient au service du vendredi.
	bloc := ProchainsDeparts(d, nil, heureParis(5, 0, 20))
	verifier(t, bloc, versFourragere, "00:30")
	verifier(t, bloc, versRose)
	verifier(t, bloc, ter, "08:50") // ter-3 du dimanche (demain)

	// Noël (vendredi 25, SEM retiré) : plus de métro.
	verifier(t, ProchainsDeparts(d, nil, heureParis(25, 8, 0)), versFourragere)
}

func TestTempsReel(t *testing.T) {
	d := chargerGTFSTest(t)
	majArret := func(stop string, delai int32, heure time.Time) *gtfs.TripUpdate_StopTimeUpdate {
		ev := &gtfs.TripUpdate_StopTimeEvent{Delay: proto.Int32(delai)}
		if !heure.IsZero() {
			ev.Time = proto.Int64(heure.Unix())
		}
		return &gtfs.TripUpdate_StopTimeUpdate{StopId: proto.String(stop), Departure: ev}
	}
	flux := func(majs ...*gtfs.TripUpdate) *gtfs.FeedMessage {
		f := &gtfs.FeedMessage{}
		for i, m := range majs {
			f.Entity = append(f.Entity, &gtfs.FeedEntity{Id: proto.String(string(rune('a' + i))), TripUpdate: m})
		}
		return f
	}

	// 1. Par trip_id (le flux SNCF n'a pas le préfixe « TER- ») : retard de 3 min, et un train supprimé.
	rt := IndexerTempsReel(flux(
		&gtfs.TripUpdate{
			Trip:           &gtfs.TripDescriptor{TripId: proto.String("ter-1")},
			StopTimeUpdate: []*gtfs.TripUpdate_StopTimeUpdate{majArret("StopPoint:OCETrain TER-87751008", 180, time.Time{})},
		},
		&gtfs.TripUpdate{
			Trip: &gtfs.TripDescriptor{TripId: proto.String("ter-ferie"), ScheduleRelationship: gtfs.TripDescriptor_CANCELED.Enum()},
		},
	))
	bloc := ProchainsDeparts(d, rt, heureParis(4, 8, 5))
	verifier(t, bloc, ter, "08:33 +3 min", "09:00 supprimé")
	if !bloc.Groupes[3].Departs[0].TempsReel {
		t.Error("ter-1 devrait être marqué « temps réel »")
	}

	// Un train parti « en théorie » mais en retard reste affiché.
	verifier(t, ProchainsDeparts(d, rt, heureParis(4, 8, 31)), ter, "08:33 +3 min", "09:00 supprimé")
	verifier(t, ProchainsDeparts(d, nil, heureParis(4, 8, 31)), ter, "09:00")

	// 2. Identifiant inconnu : correspondance par arrêt + heure théorique (08:32 − 2 min = 08:30).
	rt = IndexerTempsReel(flux(&gtfs.TripUpdate{
		Trip:           &gtfs.TripDescriptor{TripId: proto.String("identifiant-sncf-inconnu")},
		StopTimeUpdate: []*gtfs.TripUpdate_StopTimeUpdate{majArret("StopPoint:OCETrain TER-87751008", 120, heureParis(4, 8, 32))},
	}))
	verifier(t, ProchainsDeparts(d, rt, heureParis(4, 8, 5)), ter, "08:32 +2 min", "09:00")

	// 3. Rien ne correspond : on garde l'horaire prévu.
	rt = IndexerTempsReel(flux(&gtfs.TripUpdate{
		Trip:           &gtfs.TripDescriptor{TripId: proto.String("autre")},
		StopTimeUpdate: []*gtfs.TripUpdate_StopTimeUpdate{majArret("StopPoint:OCETrain TER-87751008", 600, heureParis(4, 11, 0))},
	}))
	verifier(t, ProchainsDeparts(d, rt, heureParis(4, 8, 5)), ter, "08:30", "09:00")
}

func TestNormaliserEtHeures(t *testing.T) {
	noms := map[string]string{
		"Marseille-St-Charles":     "marseille saint charles",
		"Cinq Avenues - Longchamp": "cinq avenues longchamp",
		"GARE ST CHARLES":          "gare saint charles",
		"Fourragère":               "fourragere",
	}
	for nom, attendu := range noms {
		if got := normaliser(nom); got != attendu {
			t.Errorf("normaliser(%q) = %q, attendu %q", nom, got, attendu)
		}
	}

	heures := map[string]int{"08:05:00": 29100, "24:30:00": 88200, "7:00:00": 25200}
	for texte, attendu := range heures {
		if got, err := lireHeure(texte); err != nil || got != attendu {
			t.Errorf("lireHeure(%q) = %d, %v", texte, got, err)
		}
	}
	for _, faux := range []string{"", "8h05", "08:xx:00"} {
		if _, err := lireHeure(faux); err == nil {
			t.Errorf("lireHeure(%q) aurait dû échouer", faux)
		}
	}

	if cleArret("StopPoint:OCETrain TER-87751008") != cleArret("TER-87751008") {
		t.Error("les deux identifiants de Marseille Saint-Charles devraient correspondre")
	}
}
