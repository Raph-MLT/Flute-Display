package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // fuseau Europe/Paris inclus dans le binaire : marche même sans base de fuseaux sur le système

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"

	"flut-display/api"
	"flut-display/models"
	"flut-display/storage"
)

var paris, _ = time.LoadLocation("Europe/Paris")

// ===== Ce qu'on affiche =====

type ligneSuivie struct {
	cle          string // identifiant interne
	mode         string // titre de la colonne sur l'accueil : "Métro", "Bus", "Train"
	symbole      string
	pastille     string   // texte de la pastille : "M1", "50", "TER"
	classe       string   // couleur de la pastille (CSS)
	agence       string   // agency_id dans routes.txt
	nomCourt     string   // route_short_name ("" = toutes les lignes de l'agence)
	arret        string   // nom de l'arrêt de départ, normalisé (voir normaliser)
	cibles       []string // TER : le train doit desservir ensuite l'une de ces gares
	parDirection bool     // un groupe par direction (M1 : vers La Rose et vers La Fourragère)
	titre        string
}

var lignesSuivies = []ligneSuivie{
	{cle: "m1", mode: "Métro", symbole: "🚇", pastille: "M1", classe: "metro", agence: "RTM", nomCourt: "M1",
		arret: "cinq avenues", parDirection: true, titre: "Cinq Avenues"},
	{cle: "50", mode: "Bus", symbole: "🚌", pastille: "50", classe: "car", agence: "C13", nomCourt: "50",
		arret: "gare saint charles", titre: "Saint-Charles → Aix-en-Provence"},
	{cle: "ter", mode: "Train", symbole: "🚆", pastille: "TER", classe: "ter", agence: "TER",
		arret: "marseille saint charles", cibles: []string{"Saint-Chamas", "Istres", "Miramas"},
		titre: "Saint-Charles → Saint-Chamas, Istres, Miramas"},
}

// arretsForces : si un jour la recherche par nom ne trouve plus un arrêt (renommage dans le GTFS),
// on peut forcer ici ses stop_id, par clé de ligne. Les identifiants trouvés sont écrits dans
// les logs au chargement. Exemple : "m1": {"RTM-00002281", "RTM-00002296"},
var arretsForces = map[string][]string{}

// fluxTempsReel : les flux GTFS-RT TripUpdates à appliquer (voir api/gtfsrt.go pour la RTM et le 50).
var fluxTempsReel = []string{api.URLTempsReelSNCF}

const nbDeparts = 3

// ===== Données gardées en mémoire (seulement ce qui concerne nos lignes) =====

type DonneesGTFS struct {
	horaires   []horaire
	groupes    []groupe
	services   map[string]service
	exceptions map[string]map[string]int // service_id → date AAAAMMJJ → 1 (ajouté) ou 2 (retiré)
}

// horaire : un passage d'un trajet à notre arrêt de départ.
type horaire struct {
	groupe      string
	tripID      string // tel que dans le GTFS, ex. "TER-OCESN879503F1187…"
	tripIDCourt string // sans le préfixe de l'agence ("OCESN879503F1187…"), comme dans le flux temps réel
	serviceID   string
	stopID      string
	secondes    int // heure de départ en secondes depuis minuit du jour de service (peut dépasser 24 h)
	destination string
	dessert     []string
}

type groupe struct {
	cle       string
	ligne     ligneSuivie
	direction string
}

func (g groupe) titre() string {
	if g.direction != "" {
		return g.ligne.titre + " → " + g.direction
	}
	return g.ligne.titre
}

type service struct {
	jours      [7]bool // indice = time.Weekday (0 = dimanche)
	debut, fin string  // AAAAMMJJ : on peut les comparer comme des chaînes
}

// ===== Lecture de l'archive GTFS =====

// ChargerGTFS lit l'archive et ne garde que les passages qui nous intéressent.
func ChargerGTFS(chemin string) (*DonneesGTFS, error) {
	archive, err := api.OuvrirGTFS(chemin)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	// 1. Arrêts : le nom de chacun, les arrêts de départ possibles de chaque ligne, les gares cibles.
	noms := map[string]string{}
	departs := map[string]map[string]bool{} // clé de ligne → stop_id → true
	cibles := map[string]string{}           // stop_id → nom de la gare cible
	err = archive.Parcourir("stops.txt", func(val func(string) string) {
		id, nom := val("stop_id"), val("stop_name")
		noms[id] = nom
		n := normaliser(nom)
		for _, l := range lignesSuivies {
			forces, aForcer := arretsForces[l.cle]
			if (aForcer && slices.Contains(forces, id)) || (!aForcer && strings.Contains(n, l.arret)) {
				if departs[l.cle] == nil {
					departs[l.cle] = map[string]bool{}
				}
				departs[l.cle][id] = true
			}
			for _, c := range l.cibles {
				if strings.Contains(n, normaliser(c)) {
					cibles[id] = c
				}
			}
		}
	})
	if err != nil {
		return nil, err
	}

	// 2. Lignes suivies.
	lignesParRoute := map[string]ligneSuivie{}
	err = archive.Parcourir("routes.txt", func(val func(string) string) {
		for _, l := range lignesSuivies {
			if val("agency_id") == l.agence && (l.nomCourt == "" || val("route_short_name") == l.nomCourt) {
				lignesParRoute[val("route_id")] = l
			}
		}
	})
	if err != nil {
		return nil, err
	}

	// 3. Trajets de ces lignes.
	type trajet struct {
		ligne     ligneSuivie
		serviceID string
		headsign  string
	}
	trajets := map[string]trajet{}
	err = archive.Parcourir("trips.txt", func(val func(string) string) {
		if l, ok := lignesParRoute[val("route_id")]; ok {
			trajets[val("trip_id")] = trajet{l, val("service_id"), val("trip_headsign")}
		}
	})
	if err != nil {
		return nil, err
	}

	// 4. Passages (le gros fichier) : seulement nos trajets, à nos arrêts ou aux gares cibles.
	type passage struct {
		sequence int
		stopID   string
		secondes int
	}
	passages := map[string][]passage{}
	terminus := map[string]passage{} // dernier arrêt de chaque trajet
	var erreurHeure error
	err = archive.Parcourir("stop_times.txt", func(val func(string) string) {
		tripID := val("trip_id")
		t, ok := trajets[tripID]
		if !ok {
			return
		}
		sequence, _ := strconv.Atoi(val("stop_sequence"))
		p := passage{sequence: sequence, stopID: val("stop_id")}
		if d, vu := terminus[tripID]; !vu || p.sequence > d.sequence {
			terminus[tripID] = p
		}
		if !departs[t.ligne.cle][p.stopID] && cibles[p.stopID] == "" {
			return
		}
		heure := val("departure_time")
		if heure == "" {
			heure = val("arrival_time")
		}
		secondes, errHeure := lireHeure(heure)
		if errHeure != nil {
			if erreurHeure == nil {
				erreurHeure = fmt.Errorf("trajet %s : %w", tripID, errHeure) // on n'en garde qu'une pour le log
			}
			return
		}
		p.secondes = secondes
		passages[tripID] = append(passages[tripID], p)
	})
	if err != nil {
		return nil, err
	}
	if erreurHeure != nil {
		log.Println("GTFS : heure illisible ignorée :", erreurHeure)
	}

	d := &DonneesGTFS{services: map[string]service{}, exceptions: map[string]map[string]int{}}

	// 5. Calendrier : quels jours roule chaque service (les deux fichiers sont facultatifs).
	jours := []string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}
	err = archive.Parcourir("calendar.txt", func(val func(string) string) {
		s := service{debut: val("start_date"), fin: val("end_date")}
		for i, jour := range jours {
			s.jours[i] = val(jour) == "1"
		}
		d.services[val("service_id")] = s
	})
	if err != nil && err != api.ErrFichierAbsent {
		return nil, err
	}
	err = archive.Parcourir("calendar_dates.txt", func(val func(string) string) {
		id := val("service_id")
		if d.exceptions[id] == nil {
			d.exceptions[id] = map[string]int{}
		}
		d.exceptions[id][val("date")], _ = strconv.Atoi(val("exception_type"))
	})
	if err != nil && err != api.ErrFichierAbsent {
		return nil, err
	}

	// 6. Horaires de départ.
	for tripID, liste := range passages {
		t := trajets[tripID]
		sort.Slice(liste, func(i, j int) bool { return liste[i].sequence < liste[j].sequence })
		for _, p := range liste {
			// Notre arrêt est le terminus : c'est une arrivée, pas un départ.
			if !departs[t.ligne.cle][p.stopID] || p.sequence == terminus[tripID].sequence {
				continue
			}
			var dessert []string
			for _, q := range liste {
				if q.sequence > p.sequence && cibles[q.stopID] != "" && !slices.Contains(dessert, cibles[q.stopID]) {
					dessert = append(dessert, cibles[q.stopID])
				}
			}
			if len(t.ligne.cibles) > 0 && len(dessert) == 0 {
				continue // TER qui ne dessert ni Saint-Chamas, ni Istres, ni Miramas
			}
			direction := t.headsign
			if direction == "" {
				direction = noms[terminus[tripID].stopID]
			}
			h := horaire{
				groupe:      t.ligne.cle,
				tripID:      tripID,
				tripIDCourt: strings.TrimPrefix(tripID, t.ligne.agence+"-"),
				serviceID:   t.serviceID,
				stopID:      p.stopID,
				secondes:    p.secondes,
			}
			if t.ligne.parDirection {
				h.groupe += "|" + direction
			}
			if len(t.ligne.cibles) > 0 {
				h.destination, h.dessert = direction, dessert
			}
			d.horaires = append(d.horaires, h)
		}
	}

	// 7. Groupes affichés, et un résumé dans les logs (pour vérifier les arrêts trouvés).
	for _, l := range lignesSuivies {
		directions := map[string]bool{}
		arrets := map[string]bool{}
		nb := 0
		for _, h := range d.horaires {
			if h.groupe == l.cle || strings.HasPrefix(h.groupe, l.cle+"|") {
				directions[strings.TrimPrefix(h.groupe, l.cle+"|")] = true
				arrets[h.stopID] = true
				nb++
			}
		}
		if l.parDirection && nb > 0 {
			for _, direction := range trier(directions) {
				d.groupes = append(d.groupes, groupe{cle: l.cle + "|" + direction, ligne: l, direction: direction})
			}
		} else {
			d.groupes = append(d.groupes, groupe{cle: l.cle, ligne: l})
		}
		log.Printf("transports : %s → arrêts %v, %d horaires", l.pastille, trier(arrets), nb)
		if nb == 0 {
			log.Printf("transports : ATTENTION, aucun horaire pour %s : vérifier le nom de l'arrêt (ou arretsForces)", l.pastille)
		}
	}
	return d, nil
}

func trier(ensemble map[string]bool) []string {
	var liste []string
	for k := range ensemble {
		liste = append(liste, k)
	}
	sort.Strings(liste)
	return liste
}

// lireHeure : "08:05:00" → 29100 secondes. Les heures GTFS peuvent dépasser 24 ("25:10:00" = 1 h 10 le lendemain).
func lireHeure(texte string) (int, error) {
	morceaux := strings.Split(strings.TrimSpace(texte), ":")
	if len(morceaux) != 3 {
		return 0, fmt.Errorf("heure invalide %q", texte)
	}
	total := 0
	for _, m := range morceaux {
		n, err := strconv.Atoi(m)
		if err != nil || n < 0 {
			return 0, fmt.Errorf("heure invalide %q", texte)
		}
		total = total*60 + n
	}
	return total, nil
}

var sansAccents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "ô", "o", "ö", "o", "ù", "u", "û", "u", "ü", "u", "œ", "oe",
	"-", " ", "'", " ", "’", " ",
)

// normaliser : « Marseille-St-Charles » → « marseille saint charles » (pour comparer des noms d'arrêts).
func normaliser(nom string) string {
	mots := strings.Fields(sansAccents.Replace(strings.ToLower(nom)))
	for i, m := range mots {
		switch m {
		case "st":
			mots[i] = "saint"
		case "ste":
			mots[i] = "sainte"
		}
	}
	return strings.Join(mots, " ")
}

// ===== Calcul des prochains départs =====

// actif : le service roule-t-il ce jour-là ? Les exceptions (calendar_dates) passent avant calendar.
func (d *DonneesGTFS) actif(serviceID string, jour time.Time) bool {
	date := jour.Format("20060102")
	if e, ok := d.exceptions[serviceID][date]; ok {
		return e == 1
	}
	s, ok := d.services[serviceID]
	return ok && s.debut <= date && date <= s.fin && s.jours[jour.Weekday()]
}

// debutJourService : référence des heures GTFS, « midi moins 12 h » (correct même les jours de changement d'heure).
func debutJourService(jour time.Time) time.Time {
	return time.Date(jour.Year(), jour.Month(), jour.Day(), 12, 0, 0, 0, paris).Add(-12 * time.Hour)
}

// ProchainsDeparts calcule les 3 prochains départs de chaque groupe, avec le temps réel s'il y en a.
func ProchainsDeparts(d *DonneesGTFS, rt *TempsReel, maintenant time.Time) models.BlocTransports {
	maintenant = maintenant.In(paris)
	aujourdhui := time.Date(maintenant.Year(), maintenant.Month(), maintenant.Day(), 0, 0, 0, 0, paris)
	// Hier : pour les trajets après minuit (heures GTFS > 24 h). Demain : pour le soir tard.
	jours := []time.Time{aujourdhui.AddDate(0, 0, -1), aujourdhui, aujourdhui.AddDate(0, 0, 1)}

	parGroupe := map[string][]models.Depart{}
	for _, h := range d.horaires {
		for _, jour := range jours {
			if !d.actif(h.serviceID, jour) {
				continue
			}
			dep := models.Depart{
				Prevu:       debutJourService(jour).Add(time.Duration(h.secondes) * time.Second),
				Destination: h.destination,
				Dessert:     h.dessert,
			}
			// Un départ prévu il y a plus d'une heure est parti, même avec du retard.
			if dep.Prevu.Before(maintenant.Add(-time.Hour)) {
				continue
			}
			dep.Reel = dep.Prevu
			rt.appliquer(&dep, h)
			if dep.Reel.Before(maintenant) {
				continue
			}
			parGroupe[h.groupe] = append(parGroupe[h.groupe], dep)
		}
	}

	var bloc models.BlocTransports
	for _, g := range d.groupes {
		departs := parGroupe[g.cle]
		sort.Slice(departs, func(i, j int) bool { return departs[i].Reel.Before(departs[j].Reel) })
		if len(departs) > nbDeparts {
			departs = departs[:nbDeparts]
		}
		bloc.Groupes = append(bloc.Groupes, models.GroupeDeparts{
			Mode: g.ligne.mode, Symbole: g.ligne.symbole,
			Ligne: g.ligne.pastille, Classe: g.ligne.classe, Titre: g.titre(), Departs: departs,
		})
	}
	return bloc
}

// ===== Temps réel (GTFS-RT) =====

type TempsReel struct {
	trajets map[string]*gtfs.TripUpdate // trip_id → mise à jour
	secours map[string][]majSecours     // clé d'arrêt → mises à jour (correspondance par heure)
}

type majSecours struct {
	prevu int64 // horaire théorique (secondes Unix) = heure annoncée − retard
	maj   *gtfs.TripUpdate_StopTimeUpdate
}

// IndexerTempsReel range les mises à jour des flux pour les retrouver vite.
func IndexerTempsReel(flux ...*gtfs.FeedMessage) *TempsReel {
	rt := &TempsReel{trajets: map[string]*gtfs.TripUpdate{}, secours: map[string][]majSecours{}}
	for _, f := range flux {
		for _, entite := range f.GetEntity() {
			tu := entite.GetTripUpdate()
			if tu == nil {
				continue
			}
			if id := tu.GetTrip().GetTripId(); id != "" {
				rt.trajets[id] = tu
			}
			for _, maj := range tu.GetStopTimeUpdate() {
				ev := evenement(maj)
				if ev.GetTime() > 0 && ev.Delay != nil {
					cle := cleArret(maj.GetStopId())
					rt.secours[cle] = append(rt.secours[cle], majSecours{ev.GetTime() - int64(ev.GetDelay()), maj})
				}
			}
		}
	}
	return rt
}

// appliquer corrige un départ avec le temps réel :
// d'abord par trip_id ; sinon par arrêt + heure théorique (à 2 minutes près) ; sinon on garde l'horaire prévu.
func (rt *TempsReel) appliquer(dep *models.Depart, h horaire) {
	if rt == nil {
		return
	}
	tu := rt.trajets[h.tripID]
	if tu == nil {
		tu = rt.trajets[h.tripIDCourt]
	}
	if tu != nil {
		if tu.GetTrip().GetScheduleRelationship() == gtfs.TripDescriptor_CANCELED {
			dep.TempsReel, dep.Supprime = true, true
			return
		}
		for _, maj := range tu.GetStopTimeUpdate() {
			if cleArret(maj.GetStopId()) == cleArret(h.stopID) {
				appliquerMaj(dep, maj)
				return
			}
		}
		// shortcut: si le trajet est connu mais pas notre arrêt, on ne propage pas le retard
		// d'un arrêt précédent ; à faire si un flux ne liste pas tous les arrêts.
		return
	}
	for _, s := range rt.secours[cleArret(h.stopID)] {
		if ecart := s.prevu - dep.Prevu.Unix(); ecart >= -120 && ecart <= 120 {
			appliquerMaj(dep, s.maj)
			return
		}
	}
}

func appliquerMaj(dep *models.Depart, maj *gtfs.TripUpdate_StopTimeUpdate) {
	dep.TempsReel = true
	if maj.GetScheduleRelationship() == gtfs.TripUpdate_StopTimeUpdate_SKIPPED {
		dep.Supprime = true
		return
	}
	ev := evenement(maj)
	switch {
	case ev.GetTime() > 0:
		dep.Reel = time.Unix(ev.GetTime(), 0).In(paris)
	case ev.Delay != nil:
		dep.Reel = dep.Prevu.Add(time.Duration(ev.GetDelay()) * time.Second)
	}
}

// evenement : le départ s'il est donné, sinon l'arrivée.
func evenement(maj *gtfs.TripUpdate_StopTimeUpdate) *gtfs.TripUpdate_StopTimeEvent {
	if maj.GetDeparture() != nil {
		return maj.GetDeparture()
	}
	return maj.GetArrival()
}

// cleArret : la fin de l'identifiant, après le dernier « - ».
// "TER-87751008" et "StopPoint:OCETrain TER-87751008" donnent tous deux "87751008" (code UIC de la gare).
func cleArret(stopID string) string {
	return stopID[strings.LastIndex(stopID, "-")+1:]
}

// ===== Chargement en arrière-plan et cache =====

var etatTransports struct {
	sync.Mutex
	donnees *DonneesGTFS
	bloc    *models.BlocTransports
	date    time.Time
}

// BlocTransports renvoie les prochains départs (nil si les horaires ne sont pas encore chargés).
// Le résultat est gardé 30 s : le flux temps réel n'est donc pas téléchargé plus d'une fois toutes les 30 s.
func BlocTransports() *models.BlocTransports {
	etatTransports.Lock()
	defer etatTransports.Unlock()
	if etatTransports.donnees == nil {
		return nil
	}
	if etatTransports.bloc != nil && time.Since(etatTransports.date) < 30*time.Second {
		return etatTransports.bloc
	}
	var flux []*gtfs.FeedMessage
	for _, url := range fluxTempsReel {
		f, err := api.TripUpdates(url)
		if err != nil {
			log.Println("temps réel indisponible :", err)
			continue
		}
		flux = append(flux, f)
	}
	bloc := ProchainsDeparts(etatTransports.donnees, IndexerTempsReel(flux...), time.Now())
	etatTransports.bloc, etatTransports.date = &bloc, time.Now()
	return &bloc
}

// DemarrerTransports charge les horaires au démarrage (en les téléchargeant si besoin),
// puis les retélécharge une fois par semaine. Tourne en arrière-plan : le site démarre tout de suite.
func DemarrerTransports() {
	chemin := filepath.Join(storage.DossierGTFS, "mamp.zip")
	go func() {
		mettreAJourGTFS(chemin, false)
		ticker := time.NewTicker(7 * 24 * time.Hour)
		for range ticker.C {
			mettreAJourGTFS(chemin, true)
		}
	}()
}

func mettreAJourGTFS(chemin string, forcer bool) {
	info, err := os.Stat(chemin)
	if forcer || err != nil || time.Since(info.ModTime()) > 7*24*time.Hour {
		log.Println("GTFS : téléchargement…")
		if err := api.TelechargerGTFS(chemin); err != nil {
			log.Println("GTFS : téléchargement impossible (on garde l'ancienne archive s'il y en a une) :", err)
		}
	}
	debut := time.Now()
	donnees, err := ChargerGTFS(chemin)
	if err != nil {
		log.Println("GTFS : lecture impossible :", err)
		return
	}
	log.Printf("GTFS : %d horaires chargés en %s", len(donnees.horaires), time.Since(debut).Round(time.Millisecond))
	etatTransports.Lock()
	etatTransports.donnees, etatTransports.bloc = donnees, nil
	etatTransports.Unlock()
}
