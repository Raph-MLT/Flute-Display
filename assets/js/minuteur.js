// Minuteur partagé : timer de repos du sport ET Pomodoro de l'accueil.
// Contient : le compte à rebours (classe Minuteur), le bip, et formatTemps.

// formatTemps(90) → "1:30"
function formatTemps(secondes) {
  const s = Math.max(0, Math.ceil(secondes));
  return Math.floor(s / 60) + ":" + String(s % 60).padStart(2, "0");
}

// ----- Son -----
// Les navigateurs bloquent le son tant qu'on n'a pas touché la page :
// activerSon() doit être appelé pendant un appui (on l'appelle à chaque appui, c'est sans effet ensuite).
let contexteAudio = null;

function activerSon() {
  try {
    contexteAudio = contexteAudio || new AudioContext();
    contexteAudio.resume();
  } catch (e) { /* pas de son disponible : tant pis */ }
}
document.addEventListener("pointerdown", activerSon);

// bip() joue quelques bips courts générés par un oscillateur (pas de fichier son).
function bip(frequence = 880, repetitions = 3) {
  // Sur l'écran du salon, Chromium est lancé avec --autoplay-policy=no-user-gesture-required :
  // le son marche alors même si personne n'a touché l'écran (utile pour le Pomodoro).
  if (!contexteAudio) activerSon();
  if (!contexteAudio) return;
  const duree = 0.25; // secondes
  for (let i = 0; i < repetitions; i++) {
    const debut = contexteAudio.currentTime + i * duree * 1.6;
    const oscillateur = contexteAudio.createOscillator();
    const volume = contexteAudio.createGain();
    oscillateur.frequency.value = frequence;
    volume.gain.setValueAtTime(0.4, debut);
    volume.gain.exponentialRampToValueAtTime(0.001, debut + duree); // fondu pour éviter un « clic »
    oscillateur.connect(volume).connect(contexteAudio.destination);
    oscillateur.start(debut);
    oscillateur.stop(debut + duree);
  }
}

// ----- Compte à rebours -----
// Le temps restant se calcule à partir de l'heure de fin prévue (Date.now()),
// pas en comptant les secondes : pas de dérive, même si le navigateur ralentit l'onglet.
//
// L'état est un objet simple qu'on peut sauvegarder et recharger :
//   { fin: horodatage en ms (null si en pause), reste: ms restantes si en pause, total: durée du cercle en ms }
class Minuteur {
  constructor(surTic, surFin) {
    this.surTic = surTic; // appelée ~5 fois par seconde avec (resteMs, totalMs)
    this.surFin = surFin; // appelée une fois, à 0
    this.etat = null;
    this.intervalle = null;
  }

  demarrer(ms) {
    this.reprendreEtat({ fin: Date.now() + ms, reste: null, total: ms });
  }

  // reprendreEtat : repartir d'un état sauvegardé (après un rechargement de page).
  reprendreEtat(etat) {
    this.etat = etat;
    clearInterval(this.intervalle);
    this.intervalle = setInterval(() => this.tic(), 200);
    this.tic();
  }

  resteMs() {
    if (!this.etat) return 0;
    return this.etat.fin !== null ? this.etat.fin - Date.now() : this.etat.reste;
  }

  // ajouter(15000) ou ajouter(-15000) : boutons +X s / −X s.
  ajouter(ms) {
    if (!this.etat) return;
    if (this.etat.fin !== null) this.etat.fin += ms;
    else this.etat.reste = Math.max(0, this.etat.reste + ms);
    this.etat.total = Math.max(this.etat.total, this.resteMs()); // le cercle ne déborde jamais
    this.tic();
  }

  pause() {
    if (!this.etat || this.etat.fin === null) return;
    this.etat.reste = this.etat.fin - Date.now();
    this.etat.fin = null;
  }

  reprendre() {
    if (!this.etat || this.etat.fin !== null) return;
    this.etat.fin = Date.now() + this.etat.reste;
    this.etat.reste = null;
  }

  arreter() {
    clearInterval(this.intervalle);
    this.etat = null;
  }

  tic() {
    if (!this.etat) return;
    const reste = this.resteMs();
    if (reste <= 0) {
      this.arreter();
      this.surFin();
      return;
    }
    this.surTic(reste, this.etat.total);
  }
}
