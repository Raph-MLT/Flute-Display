package models

// Settings correspond au fichier data/settings.json.
type Settings struct {
	Colocs                 []Coloc          `json:"colocs"`
	Affichage              string           `json:"affichage"` // "infos" ou "diaporama"
	DiaporamaIntervalleSec int              `json:"diaporamaIntervalleSec"`
	Wifi                   Wifi             `json:"wifi"`
	Timer                  Timer            `json:"timer"`
	Pomodoro               PomodoroReglages `json:"pomodoro"`
	Meteo                  MeteoReglages    `json:"meteo"`
}

type Coloc struct {
	ID  string `json:"id"`
	Nom string `json:"nom"`
}

type Wifi struct {
	SSID       string `json:"ssid"`
	MotDePasse string `json:"motDePasse"`
	Securite   string `json:"securite"` // "WPA", "WEP" ou "nopass"
}

type Timer struct {
	PasSecondes int `json:"pasSecondes"`
}

type PomodoroReglages struct {
	TravailMin             int `json:"travailMin"`
	PauseMin               int `json:"pauseMin"`
	GrandePauseMin         int `json:"grandePauseMin"`
	CyclesAvantGrandePause int `json:"cyclesAvantGrandePause"`
}

type MeteoReglages struct {
	NomLieu   string  `json:"nomLieu"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
