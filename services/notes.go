package services

import (
	"fmt"
	"log"
	"slices"
	"sort"
	"time"
	"unicode/utf8"

	"flut-display/models"
	"flut-display/storage"
)

var ErrNoteIntrouvable = fmt.Errorf("post-it %w", ErrIntrouvable)

// DureesNote : choix possibles dans le formulaire, en jours (0 = illimitée).
var DureesNote = []int{0, 5, 15, 30}

// La spec dit 12, mais avec le bloc transports il ne reste que 2 rangées de 4 sur l'accueil.
// À revoir avec la mise en page de l'accueil.
const maxNotesAccueil = 8

// ValiderNote renvoie un message d'erreur lisible, ou "" si tout est bon.
func ValiderNote(texte, signature string, dureeJours int) string {
	switch {
	case texte == "":
		return "Le message est obligatoire."
	case utf8.RuneCountInString(texte) > 200:
		return "Le message ne doit pas dépasser 200 caractères."
	case signature == "":
		return "La signature est obligatoire."
	case utf8.RuneCountInString(signature) > 20:
		return "La signature ne doit pas dépasser 20 caractères."
	case !slices.Contains(DureesNote, dureeJours):
		return "Durée invalide."
	}
	return ""
}

// Expiree : vrai si la note a une date d'expiration et qu'elle est passée.
func Expiree(n models.Note, maintenant time.Time) bool {
	return n.ExpireLe != nil && !maintenant.Before(*n.ExpireLe)
}

// NotesActives enlève les notes expirées et trie les plus récentes en premier.
func NotesActives(notes []models.Note, maintenant time.Time) []models.Note {
	var actives []models.Note
	// On parcourt de la fin (dernière ajoutée) au début, puis tri stable :
	// deux notes créées dans la même seconde restent dans le bon ordre.
	for i := len(notes) - 1; i >= 0; i-- {
		if !Expiree(notes[i], maintenant) {
			actives = append(actives, notes[i])
		}
	}
	sort.SliceStable(actives, func(i, j int) bool { return actives[i].CreeLe.After(actives[j].CreeLe) })
	return actives
}

// DureeProposee préremplit le formulaire de modification : la plus petite durée
// qui couvre le temps restant (la durée repart de maintenant à l'enregistrement).
func DureeProposee(n models.Note, maintenant time.Time) int {
	if n.ExpireLe == nil {
		return 0
	}
	joursRestants := n.ExpireLe.Sub(maintenant).Hours() / 24
	for _, d := range DureesNote[1:] {
		if joursRestants <= float64(d) {
			return d
		}
	}
	return DureesNote[len(DureesNote)-1]
}

func ListerNotes() ([]models.Note, error) {
	notes, err := storage.Notes.Lire()
	if err != nil {
		return nil, err
	}
	return NotesActives(notes, time.Now()), nil
}

// NotesAccueil : les 12 plus récentes, et le nombre de celles qui ne rentrent pas.
func NotesAccueil() (models.BlocNotes, error) {
	notes, err := ListerNotes()
	if err != nil {
		return models.BlocNotes{}, err
	}
	if len(notes) > maxNotesAccueil {
		return models.BlocNotes{Notes: notes[:maxNotesAccueil], Autres: len(notes) - maxNotesAccueil}, nil
	}
	return models.BlocNotes{Notes: notes}, nil
}

func TrouverNote(id string) (models.Note, error) {
	notes, err := ListerNotes()
	if err != nil {
		return models.Note{}, err
	}
	for _, n := range notes {
		if n.ID == id {
			return n, nil
		}
	}
	return models.Note{}, ErrNoteIntrouvable
}

func expiration(maintenant time.Time, dureeJours int) *time.Time {
	if dureeJours == 0 {
		return nil
	}
	fin := maintenant.AddDate(0, 0, dureeJours)
	return &fin
}

func CreerNote(texte, signature string, dureeJours int) error {
	maintenant := time.Now().Truncate(time.Second)
	note := models.Note{
		ID:        storage.NouvelID(),
		Texte:     texte,
		Signature: signature,
		CreeLe:    maintenant,
		ExpireLe:  expiration(maintenant, dureeJours),
	}
	return storage.Notes.Modifier(func(notes *[]models.Note) error {
		*notes = append(*notes, note)
		return nil
	})
}

func ModifierNote(id, texte, signature string, dureeJours int) error {
	maintenant := time.Now().Truncate(time.Second)
	return storage.Notes.Modifier(func(notes *[]models.Note) error {
		for i := range *notes {
			n := &(*notes)[i]
			if n.ID == id && !Expiree(*n, maintenant) {
				n.Texte = texte
				n.Signature = signature
				n.ExpireLe = expiration(maintenant, dureeJours)
				return nil
			}
		}
		return ErrNoteIntrouvable
	})
}

// SupprimerNote ne renvoie pas d'erreur si la note n'existe déjà plus (double appui).
func SupprimerNote(id string) error {
	return storage.Notes.Modifier(func(notes *[]models.Note) error {
		*notes = slices.DeleteFunc(*notes, func(n models.Note) bool { return n.ID == id })
		return nil
	})
}

// NettoyerNotes retire les notes expirées du fichier et renvoie combien ont été supprimées.
func NettoyerNotes() (int, error) {
	maintenant := time.Now()
	supprimees := 0
	err := storage.Notes.Modifier(func(notes *[]models.Note) error {
		avant := len(*notes)
		*notes = slices.DeleteFunc(*notes, func(n models.Note) bool { return Expiree(n, maintenant) })
		supprimees = avant - len(*notes)
		return nil
	})
	return supprimees, err
}

// DemarrerNettoyageNotes lance une goroutine qui nettoie au démarrage puis toutes les heures.
func DemarrerNettoyageNotes() {
	go func() {
		ticker := time.NewTicker(time.Hour)
		for {
			n, err := NettoyerNotes()
			if err != nil {
				log.Println("nettoyage des post-it :", err)
			} else if n > 0 {
				log.Printf("%d post-it expiré(s) supprimé(s)", n)
			}
			<-ticker.C
		}
	}()
}
