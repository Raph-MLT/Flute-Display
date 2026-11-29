// Mode séance : tout se passe ici, sans recharger la page.
// Écrans : depart → exercice → repos → exercice → … → recap, et pause à tout moment.
// Utilise Minuteur, bip et formatTemps de minuteur.js (chargé avant ce fichier).

const $ = (id) => document.getElementById(id);
const main = document.querySelector("main.seance");
const programme = JSON.parse($("programme").textContent);
const colocId = main.dataset.coloc;
const pas = Number(main.dataset.pas) * 1000; // boutons +X s / −X s, en ms
const cle = "seance-" + programme.id;

// ----- État, sauvegardé dans le sessionStorage pour survivre à un rechargement -----

function nouvelEtat() {
  return {
    ecran: "depart",
    debut: null,
    fin: null,
    index: 0, // exercice en cours
    faites: programme.exercices.map(() => 0), // séries faites par exercice
    repos: null, // état du minuteur pendant un repos (voir minuteur.js)
    envoyee: false,
  };
}

function charger() {
  try {
    const etat = JSON.parse(sessionStorage.getItem(cle));
    // Une séance déjà enregistrée ne se reprend pas : on en commence une nouvelle.
    if (etat && !etat.envoyee && etat.faites.length === programme.exercices.length) return etat;
  } catch (e) { /* stockage indisponible ou illisible */ }
  return null;
}

function sauver() {
  try {
    sessionStorage.setItem(cle, JSON.stringify(etat));
  } catch (e) { /* stockage indisponible : la séance marche quand même */ }
}

let etat = charger() || nouvelEtat();

// ----- Affichage -----

function afficher(ecran) {
  etat.ecran = ecran;
  sauver();
  document.querySelectorAll(".ecran").forEach((section) => {
    section.hidden = section.id !== "ecran-" + ecran;
  });
  if (ecran === "exercice") majExercice();
  if (ecran === "repos") $("ensuite-repos").textContent = "Ensuite : " + texteSerie();
  if (ecran === "recap") majRecap();
}

// texteSerie : « Dips — série 2 / 3 » (la prochaine série à faire)
function texteSerie() {
  const exercice = programme.exercices[etat.index];
  return `${exercice.nom} — série ${etat.faites[etat.index] + 1} / ${exercice.series}`;
}

function majExercice() {
  const exercice = programme.exercices[etat.index];
  const suivant = programme.exercices[etat.index + 1];
  $("serie").textContent = `Série ${etat.faites[etat.index] + 1} / ${exercice.series}`;
  $("nom-exercice").textContent = exercice.nom;
  $("reps").textContent = `${exercice.reps} reps`;
  $("ensuite").textContent = suivant ? `Ensuite : ${suivant.nom}` : "Dernier exercice";
}

function majRecap() {
  const minutes = Math.round((new Date(etat.fin) - new Date(etat.debut)) / 60000);
  $("duree").textContent = "Durée : " + formatDuree(minutes);
  $("recap").replaceChildren(...programme.exercices.map((exercice, i) => {
    const ligne = document.createElement("li");
    const nom = document.createElement("span");
    const series = document.createElement("span");
    nom.textContent = exercice.nom;
    series.textContent = `${etat.faites[i]} / ${exercice.series} séries`;
    ligne.append(nom, series);
    return ligne;
  }));
}

function formatDuree(minutes) {
  if (minutes < 60) return minutes + " min";
  return Math.floor(minutes / 60) + " h " + String(minutes % 60).padStart(2, "0");
}

// ----- Timer de repos -----

const cercle = $("cercle-reste");

const minuteur = new Minuteur(
  (resteMs, totalMs) => {
    $("temps-repos").textContent = formatTemps(resteMs / 1000);
    // Le cercle (pathLength = 100) se vide : 0 = plein, 100 = vide.
    cercle.style.strokeDashoffset = 100 - (resteMs / totalMs) * 100;
  },
  () => {
    bip();
    clignoter();
    finRepos();
  },
);

function demarrerRepos(ms) {
  minuteur.demarrer(ms);
  etat.repos = minuteur.etat;
  afficher("repos");
}

function finRepos() {
  minuteur.arreter();
  etat.repos = null;
  afficher("exercice");
}

function clignoter() {
  document.body.classList.add("flash");
  setTimeout(() => document.body.classList.remove("flash"), 1200);
}

// ----- Déroulement -----

function exerciceSuivant() {
  etat.index++;
  if (etat.index >= programme.exercices.length) terminer();
  else afficher("exercice");
}

function serieFaite() {
  const exercice = programme.exercices[etat.index];
  etat.faites[etat.index]++;
  if (etat.faites[etat.index] >= exercice.series) etat.index++;
  // Dernière série de la séance : pas de repos, c'est fini.
  if (etat.index >= programme.exercices.length) terminer();
  else demarrerRepos(programme.repos * 1000);
}

function terminer() {
  minuteur.arreter();
  etat.repos = null;
  etat.fin = new Date().toISOString();
  afficher("recap");
  envoyer();
}

async function envoyer() {
  const total = etat.faites.reduce((a, b) => a + b, 0);
  if (total === 0) {
    $("envoi").textContent = "Aucune série faite : la séance n'est pas enregistrée.";
    return;
  }
  $("envoi").textContent = "Enregistrement…";
  $("reessayer").hidden = true;
  try {
    const reponse = await fetch("/api/seances", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        colocId,
        programmeId: programme.id,
        debut: etat.debut,
        fin: etat.fin,
        seriesFaites: etat.faites,
      }),
    });
    const corps = await reponse.json();
    if (!reponse.ok) throw new Error(corps.erreur || "erreur " + reponse.status);
    etat.envoyee = true;
    sauver();
    $("envoi").textContent = "Séance enregistrée ✓";
  } catch (e) {
    $("envoi").textContent = "Envoi impossible : " + e.message;
    $("reessayer").hidden = false;
  }
}

// ----- Boutons -----

$("commencer").onclick = () => {
  activerSon(); // le son est autorisé grâce à cet appui
  etat.debut = new Date().toISOString();
  afficher("exercice");
};
$("serie-faite").onclick = serieFaite;
$("passer").onclick = exerciceSuivant;
$("passer-repos").onclick = finRepos;
$("moins").onclick = () => { minuteur.ajouter(-pas); sauver(); };
$("plus").onclick = () => { minuteur.ajouter(pas); sauver(); };
document.querySelectorAll("[data-secondes]").forEach((bouton) => {
  bouton.onclick = () => demarrerRepos(Number(bouton.dataset.secondes) * 1000);
});

// Pause : fige la séance et le timer (s'il tourne).
$("pause").onclick = $("pause-repos").onclick = () => {
  minuteur.pause();
  afficher("pause");
};
$("reprendre").onclick = () => {
  if (etat.repos) {
    minuteur.reprendre();
    afficher("repos");
  } else {
    afficher("exercice");
  }
};
$("terminer").onclick = terminer;
$("reessayer").onclick = envoyer;

// Au chargement : on reprend là où on en était (ou l'écran de départ).
afficher(etat.ecran);
if (etat.repos) minuteur.reprendreEtat(etat.repos); // si le repos est déjà fini, on revient à l'exercice
if (etat.ecran === "recap") envoyer();
