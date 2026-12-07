# rriSwitcher — feuille de route

## Version 3.5.0

Chaque plateforme a sa couleur (Steam, Epic Games, Riot Games et les lanceurs à venir), appliquée aux boutons, à la barre et au bandeau du compte actif, dans les thèmes sombre et clair. Le logo de la plateforme s’affiche à gauche du titre et les logos de la barre latérale sont centrés dans leur carré de survol.

Mise à jour automatique : au démarrage (désactivable dans les réglages), rriSwitcher interroge la dernière release GitHub du dépôt indiqué par `UpdateRepository` dans `internal/relaisui/about.go`. Si le numéro est plus élevé, un bandeau propose « Télécharger et installer ». Le fichier est téléchargé depuis github.com uniquement, vérifié par son empreinte SHA-256 (champ `digest` de GitHub) puis contrôlé comme programme Windows. Après confirmation, rriSwitcher renomme son exécutable en `rriSwitcher.exe.old`, place la nouvelle version, la lance et se ferme ; la nouvelle version supprime l’ancienne au démarrage. En cas d’échec du redémarrage, l’ancienne version est remise en place.

Publier une version : augmenter `Version` dans `about.go`, lancer `Publier.ps1` (compile rriSwitcher.exe et crée la release GitHub `vX.Y.Z` avec rriSwitcher.exe en pièce jointe) ou faire la release à la main avec un fichier nommé exactement `rriSwitcher.exe` (ou `rriSwitcher-X.Y.Z.zip` qui le contient). Le dossier de rriSwitcher doit être modifiable (pas Program Files).

## Version 3.3.0

Chaque compte peut afficher un portrait importé ou son portrait automatique, ainsi qu’un fond uni ou un dégradé à deux couleurs. Le choix reste associé au compte après une bascule.

## Version 3.2.0 · 4 décembre 2026

La nouvelle interface propose deux palettes, graphite et ivoire, et un accès direct à la recherche avec Ctrl K. Les préférences sont réunies dans le fichier de réglages du moteur. Windows peut démarrer rriSwitcher dans la zone de notification. Le menu de l’icône permet d’ouvrir ou de quitter rriSwitcher.

## Livraison du 29 novembre 2026

La version **3.1.0** reprend le patch d’apparence proposé pour rriSwitcher. Le fond est opaque, la fenêtre est dimensionnée au lancement selon la zone de travail et le DPI de l’écran principal, et le redimensionnement manuel reste désactivé. Les réglages regroupent l’apparence, la langue et les commandes du lanceur.

| Priorité | Fonction livrée | Comportement |
| --- | --- | --- |
| 1 | Thème Windows | Sombre, Clair et Système pilotent les couleurs de rriSwitcher et le cadre natif. |
| 2 | Premier lancement | L’accueil illustré permet de connecter le premier compte ou d’enregistrer celui déjà ouvert dans Epic. |
| 3 | Progression | Un indicateur et un libellé accompagnent la lecture, la sauvegarde et la bascule. L’animation respecte le réglage de réduction des mouvements. |
| 4 | Portrait Epic | rriSwitcher affiche l’image du compte disponible dans le cache local du moteur. Si elle manque ou ne s’ouvre pas, le portrait illustré prend le relais. |
| 5 | Démarrage Windows | Une case dans les réglages active ou désactive l’ouverture de rriSwitcher à la connexion de l’utilisateur. |
| 6 | Taille de l’interface | Les tailles Petit, Normal et Grand modifient textes et contrôles dans la même fenêtre. |
| 7 | Langue | Français et anglais couvrent les commandes, les réglages, les messages de rriSwitcher et les notes de version. |
| 8 | Clavier | Tab rejoint les actions des comptes. Les flèches haut et bas, Début et Fin déplacent le focus. Entrée et Espace activent le bouton sélectionné. |
| 9 | Notes de mise à jour | La cloche signale la version non lue. Son ouverture affiche le détail des changements et mémorise la lecture. |

Le bandeau « Enregistrer ce compte ? » apparaît lorsque rriSwitcher détecte une connexion Epic qui ne figure pas dans les comptes enregistrés. « Plus tard » masque la proposition pour cette connexion. La page « À propos » affiche les versions de rriSwitcher et du moteur TcNo et donne accès au code source correspondant. Les réglages sont regroupés par usage.

## Suite prévue

Les alias et descriptions pourront compléter la personnalisation visuelle.

10. **Notes, tags et dernière utilisation.** Afficher les métadonnées du moteur dans une fiche de compte et permettre de modifier ses notes et ses tags.
11. **Sauvegarde et restauration.** Prévoir un parcours d’export et d’import de sauvegardes personnelles avec vérification avant restauration.
12. **Zone de notification Windows.** Ajouter un accès rapide aux comptes depuis le menu de l’icône.
13. **Autres plateformes.** Relier chaque lanceur à son moteur lorsque son intégration sera prête, puis vérifier le parcours de connexion, de sauvegarde et de bascule. Epic Games reste la plateforme prise en charge dans cette livraison.
