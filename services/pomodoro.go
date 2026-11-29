package services

import (
	"fmt"
	"math"
	"time"

	"flut-display/models"
	"flut-display/storage"
)

const (
	PhaseTravail     = "travail"
	PhasePause       = "pause"
	PhaseGrandePause = "grandePause"
)

var ErrActionInconnue = fmt.Errorf("action %w", ErrIntrouvable)

// EtatPomodoro : ce que renvoie l'API. Les champs de Pomodoro sont « aplatis » dans le JSON,
// plus la durée totale de la phase (pour savoir s'il faut afficher Démarrer ou Reprendre).
type EtatPomodoro struct {
	models.Pomodoro
	DureeSecondes int `json:"dureeSecondes"`
}

// ActionPomodoro fait avancer les phases terminées, applique l'action
// ("" = simple lecture, "demarrer", "pause", "reprendre", "reinitialiser") et enregistre.
func ActionPomodoro(action string, maintenant time.Time) (EtatPomodoro, error) {
	reglages, err := storage.Settings.Lire()
	if err != nil {
		return EtatPomodoro{}, err
	}
	r := reglages.Pomodoro
	var resultat models.Pomodoro
	err = storage.Pomodoro.Modifier(func(p *models.Pomodoro) error {
		*p = Avancer(*p, r, maintenant)
		switch action {
		case "":
		case "demarrer", "reprendre":
			*p = Demarrer(*p, maintenant)
		case "pause":
			*p = Pause(*p, maintenant)
		case "reinitialiser":
			*p = Reinitialiser(r)
		default:
			return ErrActionInconnue
		}
		resultat = *p
		return nil
	})
	if err != nil {
		return EtatPomodoro{}, err
	}
	return EtatPomodoro{resultat, int(dureePhase(resultat.Phase, r).Seconds())}, nil
}

// AjusterPomodoro est appelé quand on change les durées dans les Paramètres :
// un Pomodoro arrêté au tout début d'une phase prend tout de suite la nouvelle durée
// (sinon il afficherait encore l'ancienne, avec un bouton « Reprendre » trompeur).
func AjusterPomodoro(ancien, nouveau models.PomodoroReglages) error {
	return storage.Pomodoro.Modifier(func(p *models.Pomodoro) error {
		if !p.EnCours && p.ResteSecondes == int(dureePhase(p.Phase, ancien).Seconds()) {
			p.ResteSecondes = int(dureePhase(p.Phase, nouveau).Seconds())
		}
		return nil
	})
}

// ----- Logique pure (sans fichier), facile à tester -----

func dureePhase(phase string, r models.PomodoroReglages) time.Duration {
	minutes := r.TravailMin
	switch phase {
	case PhasePause:
		minutes = r.PauseMin
	case PhaseGrandePause:
		minutes = r.GrandePauseMin
	}
	if minutes < 1 {
		minutes = 1 // sécurité : une durée nulle ferait tourner Avancer en boucle
	}
	return time.Duration(minutes) * time.Minute
}

// phaseSuivante : travail → pause → travail … et après le dernier cycle de travail → grande pause.
func phaseSuivante(p models.Pomodoro, r models.PomodoroReglages) (string, int) {
	switch {
	case p.Phase == PhaseGrandePause:
		return PhaseTravail, 1
	case p.Phase == PhasePause:
		return PhaseTravail, p.Cycle + 1
	case p.Cycle >= r.CyclesAvantGrandePause:
		return PhaseGrandePause, p.Cycle
	default:
		return PhasePause, p.Cycle
	}
}

// Avancer passe aux phases suivantes si la phase en cours est finie
// (plusieurs d'un coup si personne n'a regardé l'écran depuis longtemps),
// puis recalcule le temps restant.
func Avancer(p models.Pomodoro, r models.PomodoroReglages, maintenant time.Time) models.Pomodoro {
	if !p.EnCours || p.FinPrevue == nil {
		return p
	}
	for !maintenant.Before(*p.FinPrevue) {
		p.Phase, p.Cycle = phaseSuivante(p, r)
		fin := p.FinPrevue.Add(dureePhase(p.Phase, r))
		p.FinPrevue = &fin
	}
	p.ResteSecondes = secondesRestantes(*p.FinPrevue, maintenant)
	return p
}

func Demarrer(p models.Pomodoro, maintenant time.Time) models.Pomodoro {
	if p.EnCours {
		return p
	}
	fin := maintenant.Add(time.Duration(p.ResteSecondes) * time.Second).Truncate(time.Second)
	p.EnCours = true
	p.FinPrevue = &fin
	return p
}

func Pause(p models.Pomodoro, maintenant time.Time) models.Pomodoro {
	if !p.EnCours || p.FinPrevue == nil {
		return p
	}
	p.ResteSecondes = secondesRestantes(*p.FinPrevue, maintenant)
	p.EnCours = false
	p.FinPrevue = nil
	return p
}

func Reinitialiser(r models.PomodoroReglages) models.Pomodoro {
	return models.Pomodoro{
		Phase:         PhaseTravail,
		Cycle:         1,
		ResteSecondes: int(dureePhase(PhaseTravail, r).Seconds()),
	}
}

// Arrondi au-dessus : le navigateur finit son décompte un peu APRÈS le serveur,
// donc quand il redemande l'état, la phase suivante a bien commencé.
func secondesRestantes(fin, maintenant time.Time) int {
	return int(math.Ceil(fin.Sub(maintenant).Seconds()))
}
