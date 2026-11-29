package services

import "errors"

// ErrIntrouvable : un coloc, une note, un programme... qui n'existe pas (ou plus).
// Les erreurs plus précises l'« enveloppent » (%w) : errors.Is(err, ErrIntrouvable) les reconnaît toutes,
// et le contrôleur répond 404.
var ErrIntrouvable = errors.New("introuvable")

// ErreurSaisie : une erreur due à ce que l'utilisateur a tapé.
// Le contrôleur affiche Message tel quel, à côté du formulaire (code 400).
type ErreurSaisie struct {
	Message string
}

func (e ErreurSaisie) Error() string {
	return e.Message
}
