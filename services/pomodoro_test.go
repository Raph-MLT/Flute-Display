package services

import (
	"errors"
	"testing"
	"time"

	"flut-display/models"
	"flut-display/storage"
)

var reglagesTest = models.PomodoroReglages{TravailMin: 25, PauseMin: 5, GrandePauseMin: 15, CyclesAvantGrandePause: 4}

func TestEnchainementDesPhases(t *testing.T) {
	p := Reinitialiser(reglagesTest)
	attendu := []struct {
		phase string
		cycle int
	}{
		{PhasePause, 1}, {PhaseTravail, 2}, {PhasePause, 2}, {PhaseTravail, 3}, {PhasePause, 3},
		{PhaseTravail, 4}, {PhaseGrandePause, 4}, {PhaseTravail, 1}, {PhasePause, 1},
	}
	for i, a := range attendu {
		p.Phase, p.Cycle = phaseSuivante(p, reglagesTest)
		if p.Phase != a.phase || p.Cycle != a.cycle {
			t.Fatalf("étape %d : %s %d, attendu %s %d", i+1, p.Phase, p.Cycle, a.phase, a.cycle)
		}
	}
}

func TestAvancerRattrapePlusieursPhases(t *testing.T) {
	debut := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	p := Demarrer(Reinitialiser(reglagesTest), debut)

	// 10 min plus tard : toujours en travail, 15 min restantes.
	p = Avancer(p, reglagesTest, debut.Add(10*time.Minute))
	if p.Phase != PhaseTravail || p.ResteSecondes != 15*60 {
		t.Errorf("après 10 min : %+v", p)
	}

	// 25 + 5 + 10 min plus tard : travail n°1 et pause finis → travail n°2, 15 min restantes.
	p = Avancer(p, reglagesTest, debut.Add(40*time.Minute))
	if p.Phase != PhaseTravail || p.Cycle != 2 || p.ResteSecondes != 15*60 {
		t.Errorf("après 40 min : %+v", p)
	}

	// Pile à la fin d'une phase, on passe à la suivante.
	p = Avancer(p, reglagesTest, debut.Add(55*time.Minute))
	if p.Phase != PhasePause || p.ResteSecondes != 5*60 {
		t.Errorf("après 55 min : %+v", p)
	}
}

func TestPauseEtReprise(t *testing.T) {
	debut := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	p := Demarrer(Reinitialiser(reglagesTest), debut)
	p = Pause(p, debut.Add(5*time.Minute))
	if p.EnCours || p.FinPrevue != nil || p.ResteSecondes != 20*60 {
		t.Fatalf("en pause : %+v", p)
	}

	// Une heure de pause ne fait rien avancer.
	p = Avancer(p, reglagesTest, debut.Add(65*time.Minute))
	if p.Phase != PhaseTravail || p.ResteSecondes != 20*60 {
		t.Errorf("après une heure en pause : %+v", p)
	}

	p = Demarrer(p, debut.Add(65*time.Minute))
	if !p.EnCours || !p.FinPrevue.Equal(debut.Add(85*time.Minute)) {
		t.Errorf("reprise : %+v", p)
	}
}

func TestActionPomodoro(t *testing.T) {
	if err := storage.Init(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	maintenant := time.Now()

	etat, err := ActionPomodoro("", maintenant)
	if err != nil || etat.EnCours || etat.ResteSecondes != 25*60 || etat.DureeSecondes != 25*60 {
		t.Fatalf("état initial : %+v, %v", etat, err)
	}
	if etat, _ = ActionPomodoro("demarrer", maintenant); !etat.EnCours {
		t.Errorf("démarrer : %+v", etat)
	}
	// Relu depuis le fichier 27 min plus tard : la pause (de 25 à 30 min) a commencé.
	if etat, _ = ActionPomodoro("", maintenant.Add(27*time.Minute)); etat.Phase != PhasePause {
		t.Errorf("27 min plus tard : %+v", etat)
	}
	if etat, _ = ActionPomodoro("reinitialiser", maintenant); etat.EnCours || etat.Phase != PhaseTravail {
		t.Errorf("réinitialiser : %+v", etat)
	}
	if _, err := ActionPomodoro("exploser", maintenant); !errors.Is(err, ErrIntrouvable) {
		t.Errorf("action inconnue : %v", err)
	}

	// Durées changées dans les Paramètres : arrêté au début → nouvelle durée ; en pause au milieu → inchangé.
	plusLong := reglagesTest
	plusLong.TravailMin = 50
	AjusterPomodoro(reglagesTest, plusLong)
	if p, _ := storage.Pomodoro.Lire(); p.ResteSecondes != 50*60 {
		t.Errorf("Pomodoro au début, travail passé à 50 min : %+v", p)
	}
	storage.Pomodoro.Ecrire(models.Pomodoro{Phase: PhaseTravail, Cycle: 1, ResteSecondes: 600})
	AjusterPomodoro(plusLong, reglagesTest)
	if p, _ := storage.Pomodoro.Lire(); p.ResteSecondes != 600 {
		t.Errorf("Pomodoro en pause au milieu : %+v", p)
	}
}
