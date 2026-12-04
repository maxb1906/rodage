# Recette Windows — Rodage (atelier : GPU, batterie, périphériques)

Validé sur la devbox : tests Go (`internal/gpu` vérification du motif, `internal/battery` calculs de décharge,
`internal/report` évaluation atelier en FR/NL/EN), `go vet` Linux et Windows, compilation windows/amd64 et
windows/arm64 de `rodage.exe` et `rodage-cli.exe`, build du frontend (tsc + vite).
**Non exécuté** : tout ce qui suit dépend d'un vrai poste Windows (WebView2, WMI, matériel).

## Carte graphique
- [ ] `rodage-cli info` : ligne « Carte graphique » avec nom, version et date du pilote (WMI Win32_VideoController).
- [ ] Onglet Atelier → Lancer (30 s) : animation, compteur d'images/s, vérifications à 0 erreur sur un poste sain.
- [ ] Le nom du GPU (WEBGL_debug_renderer_info) s'affiche ; sur un poste à 2 GPU, noter lequel WebView2 utilise.
- [ ] WebView2 sans accélération matérielle (rendu logiciel) : le test tourne quand même, débit faible — vérifier le libellé du renderer.
- [ ] Simuler une perte de contexte (désactiver/réactiver le pilote d'affichage pendant le test) : « Contexte graphique perdu », constat en échec.

## Batterie
- [ ] Portable sur secteur : « Démarrer » refusé avec « débrancher le secteur ».
- [ ] Sur batterie, 10 min, seuil 20 %, charge CPU : mesures toutes les 30 s, énergie et W cohérents avec `powercfg /batteryreport`.
- [ ] Rebrancher le secteur pendant le test : arrêt « secteur rebranché ».
- [ ] Arrêt manuel ; arrêt au seuil ; WMI root\WMI BatteryStatus/FullChargedCapacity/StaticData lisibles sans droits admin
      (sinon noter : StaticData peut demander l'admin — capacité d'origine alors absente).
- [ ] Poste sans batterie : « Pas de batterie lisible », bouton désactivé.

## Périphériques
- [ ] Webcam : aperçu vidéo (autorisation WebView2 de la caméra : vérifier qu'aucune invite bloquante ne reste).
- [ ] Micro : vumètre qui réagit à la voix.
- [ ] Haut-parleurs : bip à gauche puis à droite (vérifier l'inversion de canaux).
- [ ] Clavier : compteur et codes des touches ; AltGr, touches multimédia.
- [ ] Pixels morts : plein écran rouge/vert/bleu/blanc/noir, clic = suivant, Échap = quitter.

## Rapport
- [ ] « Enregistrer le rapport d'atelier » : rapport affiché, constats GPU/batterie/périphériques, limite « tests d'atelier ».
- [ ] HTML et PDF exportés lisibles en FR, NL, EN ; rapport listé dans l'onglet Rapports.
