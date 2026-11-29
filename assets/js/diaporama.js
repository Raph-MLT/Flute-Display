// Mode diaporama de l'accueil : les photos en plein écran, en fondu.
// - Actif seulement si « Diaporama » est choisi dans les Paramètres ET qu'il y a au moins une photo.
// - Toucher l'écran affiche les infos pendant 60 s, puis le diaporama reprend.
// - La liste (et le réglage) est relue toutes les 5 min : pas besoin de recharger la page.

const diaporama = document.getElementById("diaporama");
const images = [document.getElementById("diapo-a"), document.getElementById("diapo-b")];
let photos = [];
let intervalleMs = 8000;
let actif = false;
let indexPhoto = -1;
let imageVisible = 0; // laquelle des 2 images est affichée (on alterne pour faire le fondu)
let attentePhoto = null;
let attenteInfos = null;

async function chargerListe() {
  try {
    const reponse = await fetch("/photos.json");
    if (!reponse.ok) return;
    const donnees = await reponse.json();
    photos = donnees.photos;
    intervalleMs = donnees.intervalleSec * 1000;
    const etaitActif = actif;
    actif = donnees.actif && photos.length > 0;
    if (!actif) cacherDiaporama();
    else if (!etaitActif) afficherDiaporama();
  } catch (e) { /* serveur injoignable : on garde l'état actuel */ }
}

function afficherDiaporama() {
  if (!actif) return;
  diaporama.hidden = false;
  // Une fenêtre ouverte (QR code, Pomodoro) resterait par-dessus les photos.
  document.querySelectorAll("dialog[open]").forEach((d) => d.close());
  document.body.classList.add("diaporama-actif"); // le temps du Pomodoro en cours reste visible (style.css)
  if (!attentePhoto) photoSuivante();
}

function cacherDiaporama() {
  diaporama.hidden = true;
  document.body.classList.remove("diaporama-actif");
  clearTimeout(attentePhoto);
  attentePhoto = null;
}

function photoSuivante() {
  if (photos.length > 0) {
    indexPhoto = (indexPhoto + 1) % photos.length;
    const suivante = images[1 - imageVisible];
    // On attend que la photo soit chargée avant le fondu (sinon on verrait une image vide).
    suivante.onload = () => {
      suivante.classList.add("visible");
      images[imageVisible].classList.remove("visible");
      imageVisible = 1 - imageVisible;
    };
    suivante.src = photos[indexPhoto];
  }
  attentePhoto = setTimeout(photoSuivante, intervalleMs);
}

// Toucher le diaporama (ailleurs que sur le bouton Sport) : infos pendant 60 s.
diaporama.addEventListener("click", (e) => {
  if (e.target.closest("a")) return;
  cacherDiaporama();
  relancerAttenteInfos();
});

// Tant que quelqu'un touche l'écran pendant les infos, on repousse le retour du diaporama.
document.addEventListener("pointerdown", () => {
  if (actif && diaporama.hidden) relancerAttenteInfos();
});

function relancerAttenteInfos() {
  clearTimeout(attenteInfos);
  attenteInfos = setTimeout(afficherDiaporama, 60 * 1000);
}

chargerListe();
setInterval(chargerListe, 5 * 60 * 1000);
