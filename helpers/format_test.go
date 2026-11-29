package helpers

import (
	"testing"
	"time"
)

func TestDuree(t *testing.T) {
	debut := time.Date(2026, 11, 28, 18, 0, 0, 0, time.UTC)
	cas := map[time.Duration]string{
		42*time.Minute + 20*time.Second: "42 min",
		65 * time.Minute:                "1 h 05",
		2 * time.Hour:                   "2 h 00",
	}
	for duree, attendu := range cas {
		if got := Duree(debut, debut.Add(duree)); got != attendu {
			t.Errorf("%v : %q, attendu %q", duree, got, attendu)
		}
	}
}

func TestDans(t *testing.T) {
	cas := map[time.Duration]string{
		20 * time.Second:                "maintenant",
		4*time.Minute + 30*time.Second:  "dans 4 min",
		65*time.Minute + 10*time.Second: "dans 1 h 05",
	}
	for duree, attendu := range cas {
		if got := Dans(time.Now().Add(duree)); got != attendu {
			t.Errorf("%v : %q, attendu %q", duree, got, attendu)
		}
	}
}

func TestIlYA(t *testing.T) {
	cas := map[time.Duration]string{
		10 * time.Second:             "à l'instant",
		5 * time.Minute:              "il y a 5 min",
		2*time.Hour + 10*time.Minute: "il y a 2 h",
		50 * time.Hour:               "il y a 2 j",
	}
	for duree, attendu := range cas {
		if got := IlYA(time.Now().Add(-duree)); got != attendu {
			t.Errorf("il y a %v : %q, attendu %q", duree, got, attendu)
		}
	}
}
