// Pomodoro de l'accueil.
// L'état est sur le serveur (le même sur tous les appareils) : ici on affiche le décompte
// et on envoie les actions. Utilise Minuteur, bip et formatTemps de minuteur.js.

const blocPomodoro = document.getElementById("bloc-pomodoro");
const tempsPomodoro = document.getElementById("pomodoro-temps");
const boutonPrincipal = document.getElementById("pomodoro-principal");
const ongletPomodoro = document.getElementById("onglet-pomodoro"); // raccourci en haut à droite
const texteOnglet = document.getElementById("onglet-pomodoro-texte");
const nomsPhases = { travail: "Travail", pause: "Pause", grandePause: "Grande pause" };
let etatPomodoro = null;

const minuteurPomodoro = new Minuteur(
  (resteMs) => { tempsPomodoro.textContent = texteOnglet.textContent = formatTemps(resteMs / 1000); },
  () => {
    // Bip aigu quand le travail finit (place à la pause), plus grave quand la pause finit.
    bip(etatPomodoro.phase === "travail" ? 880 : 520);
    setTimeout(synchroniserPomodoro, 500); // le serveur nous dit quelle phase commence
  },
);

function afficherPomodoro(etat) {
  etatPomodoro = etat;
  blocPomodoro.dataset.phase = etat.phase; // la couleur change avec la phase (voir style.css)
  blocPomodoro.classList.toggle("en-cours", etat.enCours);
  ongletPomodoro.dataset.phase = etat.phase;
  ongletPomodoro.classList.toggle("en-cours", etat.enCours);
  document.getElementById("pomodoro-phase").textContent =
    nomsPhases[etat.phase] + (etat.phase === "travail" ? " · n°" + etat.cycle : "");

  if (etat.enCours) {
    // On part du temps restant envoyé par le serveur plutôt que de finPrevue :
    // ça marche même si l'horloge du Raspberry et celle du serveur ne sont pas réglées pareil.
    minuteurPomodoro.demarrer(etat.resteSecondes * 1000);
    boutonPrincipal.textContent = "⏸ Pause";
  } else {
    minuteurPomodoro.arreter();
    tempsPomodoro.textContent = formatTemps(etat.resteSecondes);
    const commence = etat.resteSecondes < etat.dureeSecondes;
    boutonPrincipal.textContent = commence ? "▶ Reprendre" : "▶ Démarrer";
    texteOnglet.textContent = commence ? tempsPomodoro.textContent : "Pomodoro"; // en pause : le temps restant
  }
}

async function appelerPomodoro(methode, url) {
  try {
    const reponse = await fetch(url, { method: methode });
    if (reponse.ok) afficherPomodoro(await reponse.json());
  } catch (e) { /* serveur injoignable : on réessaiera à la prochaine synchro */ }
}

function synchroniserPomodoro() {
  appelerPomodoro("GET", "/api/pomodoro");
}

boutonPrincipal.onclick = () => {
  const action = etatPomodoro && etatPomodoro.enCours ? "pause" : "demarrer";
  appelerPomodoro("POST", "/api/pomodoro/" + action);
};
document.getElementById("pomodoro-reinitialiser").onclick = () => appelerPomodoro("POST", "/api/pomodoro/reinitialiser");

synchroniserPomodoro();
setInterval(synchroniserPomodoro, 30 * 1000); // si quelqu'un l'a lancé depuis son téléphone
