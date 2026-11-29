// Formulaire de programme : ajouter, retirer et déplacer des exercices.
const liste = document.getElementById("exercices");
const modele = document.getElementById("modele-exercice");

// Le serveur lit exercices[0][nom], exercices[1][nom]... dans l'ordre :
// on renumérote après chaque changement.
function renumeroter() {
  liste.querySelectorAll(".exercice").forEach((ligne, i) => {
    ligne.querySelectorAll("[data-champ]").forEach((champ) => {
      champ.name = `exercices[${i}][${champ.dataset.champ}]`;
    });
  });
}

document.getElementById("ajouter-exercice").addEventListener("click", () => {
  liste.append(modele.content.cloneNode(true));
  renumeroter();
  liste.lastElementChild.querySelector("input").focus();
});

// Un seul écouteur pour tous les boutons ↑ ↓ Retirer, même ceux ajoutés plus tard.
liste.addEventListener("click", (e) => {
  const bouton = e.target.closest("button[data-action]");
  if (!bouton) return;
  const ligne = bouton.closest(".exercice");
  const action = bouton.dataset.action;
  if (action === "retirer" && liste.children.length > 1) ligne.remove();
  if (action === "monter" && ligne.previousElementSibling) ligne.previousElementSibling.before(ligne);
  if (action === "descendre" && ligne.nextElementSibling) ligne.nextElementSibling.after(ligne);
  renumeroter();
});

renumeroter();
