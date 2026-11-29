// Horloge : mise à jour chaque seconde avec l'heure du navigateur.
function majHorloge() {
  const maintenant = new Date();
  document.getElementById("date").textContent =
    maintenant.toLocaleDateString("fr-FR", { weekday: "short", day: "numeric", month: "short" });
  const heure = maintenant.toLocaleTimeString("fr-FR", { hour: "2-digit", minute: "2-digit" });
  document.getElementById("heure").textContent = heure;
  document.getElementById("diaporama-heure").textContent = heure; // petite heure du diaporama
}
majHorloge();
setInterval(majHorloge, 1000);

// Recharge le contenu d'un bloc depuis son partial, sans recharger la page
// (un rechargement remettrait les timers JS à zéro).
function rafraichir(idBloc, url, intervalleMs) {
  setInterval(async () => {
    const bloc = document.getElementById(idBloc);
    // Un post-it est ouvert : on ne le referme pas sous le doigt de quelqu'un.
    if (bloc.querySelector("details[open]")) return;
    try {
      const reponse = await fetch(url);
      if (reponse.ok) {
        bloc.innerHTML = await reponse.text();
      }
    } catch (e) {
      // Serveur injoignable : on garde l'ancien contenu et on réessaiera au prochain tour.
    }
  }, intervalleMs);
}

rafraichir("bloc-meteo", "/partials/meteo", 10 * 60 * 1000);
rafraichir("bloc-notes", "/partials/notes", 30 * 1000);
rafraichir("bloc-transports", "/partials/transports", 30 * 1000);

// QR code Wi-Fi : toucher la miniature l'affiche en grand, toucher n'importe où le referme.
const qrGrand = document.getElementById("qr-grand");
if (qrGrand) {
  document.getElementById("qr-ouvrir").onclick = () => qrGrand.showModal();
  qrGrand.onclick = () => qrGrand.close();
}

// Pomodoro : le raccourci en haut à droite l'ouvre dans une fenêtre ; toucher à côté la referme.
const fenetrePomodoro = document.getElementById("fenetre-pomodoro");
document.getElementById("onglet-pomodoro").onclick = () => fenetrePomodoro.showModal();
fenetrePomodoro.onclick = (e) => { if (e.target === fenetrePomodoro) fenetrePomodoro.close(); };

// Un post-it ouvert (boutons Modifier / Supprimer visibles) se referme tout seul après 15 s.
// "toggle" ne remonte pas dans la page : on l'écoute en phase de capture (true).
document.getElementById("bloc-notes").addEventListener("toggle", (e) => {
  if (e.target.open) setTimeout(() => { e.target.open = false; }, 15000);
}, true);
