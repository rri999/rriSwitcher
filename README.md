<p align="center"><img src="cmd/relais/ui/art/brand.png" width="60" alt="Logo R de rriSwitcher"></p>

# rriSwitcher

Gestionnaire de comptes pour **Windows x64**, basé sur le moteur libre [TcNo Account Switcher](https://github.com/TCNOco/TcNo-Acc-Switcher). L’application s’appelait auparavant **Relais**.

[Téléchargements](https://github.com/rri999/rriSwitcher/releases) · [Code source](https://github.com/rri999/rriSwitcher) · [Licence GPL](LICENSE)

| Plateforme | Comment retrouver ses comptes |
| --- | --- |
| Epic Games classique | Connectez-vous dans le client classique avec **Se souvenir de moi**, sélectionnez **Classique** dans rriSwitcher et enregistrez le profil. |
| Epic Games Aperçu | Choisissez **Aperçu**, connectez-vous dans ce lanceur et confirmez le compte détecté. |
| Steam | Les profils mémorisés dans le client Steam apparaissent automatiquement. |
| Riot Games | Connectez-vous dans Riot Client et enregistrez la session depuis la page Riot. |

rriSwitcher regroupe vos comptes Epic Games, Steam et Riot Games. Choisissez une plateforme, puis **Utiliser** à côté du compte souhaité.

## Installer

1. Dans **Releases** sur le dépôt de rriSwitcher, téléchargez **rriSwitcher.exe** et **SHA256SUMS.txt** de la même version.
2. Dans le dossier de téléchargement, ouvrez PowerShell et exécutez `Get-FileHash -Algorithm SHA256 .\rriSwitcher.exe`. Comparez les 64 caractères au SHA-256 indiqué sur la page de la version.
3. Placez **rriSwitcher.exe** dans un dossier durable et ouvrez-le. Pour une version non signée, Windows peut signaler un éditeur inconnu. Vérifiez le dépôt et l’empreinte avant de décider de l’exécuter.
4. Suivez le tutoriel ou cliquez sur **Passer**. Il reste accessible dans **Réglages → Général**.

## Compatibilité Epic Games

Sur la page **Epic Games**, choisissez **Classique** ou **Aperçu**. rriSwitcher mémorise ce choix et affiche une liste commune. Chaque session reste associée à son édition. Pour un compte enregistré dans les deux éditions, la ligne correspond à l’édition sélectionnée. Sur une installation existante, les comptes de la version 3.6 restent sous **Aperçu**.

Pour le lanceur classique, fermez l’autre édition si elle est ouverte, connectez-vous dans le client classique avec **Se souvenir de moi**, puis cliquez sur **Enregistrer** dans rriSwitcher. Saisissez un nom si le client fournit uniquement un identifiant. Si le client est installé ailleurs, ouvrez **Réglages → Lanceurs** depuis la page de l’édition concernée pour sélectionner son exécutable. Le mode classique reprend le profil **Epic Games (Legacy)** du moteur TcNo 4.0.9.

## Premier compte

Ouvrez votre lanceur et connectez-vous. Dans rriSwitcher, choisissez la plateforme et enregistrez le compte si nécessaire. Pour Steam, les comptes mémorisés par le client apparaissent automatiquement. Pendant une bascule, vous pouvez annuler avant l’écriture de la session. Si la fermeture a déjà été envoyée, le lanceur peut rester fermé.

Avant d’enregistrer un compte Epic ou Riot, rriSwitcher affiche la plateforme et le pseudo disponible. Pour un profil reconnu, **Actualiser la session de ce compte** met à jour son enregistrement existant. Si le pseudo est indisponible pour un nouveau profil, vérifiez le compte ouvert dans le lanceur et saisissez son nom.

Cliquez sur le portrait pour ajouter une note et des étiquettes. Cliquez sur une étiquette pour filtrer les comptes de sa plateforme et modifier sa couleur. La recherche combine les mots du pseudo, de la note, du lanceur et des étiquettes.

### Personnaliser un compte

Ouvrez sa fiche depuis son portrait. Vous pouvez choisir une image personnelle, revenir au portrait proposé, régler le fond du compte et modifier les couleurs du dégradé. Les étiquettes servent aussi de filtres. En quittant la fiche, vous retrouvez votre place dans la liste.

### Passer de Relais à rriSwitcher

Quittez Relais, y compris depuis son icône près de l’horloge si le mode tray est actif, puis lancez **rriSwitcher.exe**. Le dossier de données historique est conservé pour retrouver les comptes et les préférences. Si votre raccourci pointe encore vers l’ancien exécutable, épinglez le nouveau.

## Mode tray

Dans **Réglages → Général**, le mode tray est activé par défaut. La croix masque rriSwitcher près de l’horloge. Utilisez **Quitter** dans le menu de son icône pour fermer le logiciel. Désactivez ce mode pour que la croix quitte directement rriSwitcher. Si **Démarrer avec Windows** est activé, rriSwitcher démarre masqué avec le mode tray activé et en fenêtre avec ce mode désactivé.

## Stockage et apparence

**Réglages → Général** indique la taille du dossier local et du cache graphique. Les fichiers de cache en cours d’utilisation peuvent rester sur le disque. **Apparence** propose quatre thèmes et une option pour réduire les animations.

## Sauvegarde et restauration

**Réglages → Général → Sauvegarde et restauration** exporte les sessions Epic Games, Epic Classique et Riot Games, ainsi que les notes, étiquettes, apparences et préférences (pour Steam, seules les notes et apparences de rriSwitcher sont incluses : ses sessions restent dans le client Steam). Saisissez un mot de passe avant d’exporter pour chiffrer le fichier (AES-256-GCM, clé dérivée par PBKDF2-SHA256, 600 000 itérations). Sans mot de passe, le fichier contient vos sessions en clair : gardez-le en lieu sûr. À l’import, rriSwitcher demande le mot de passe d’une sauvegarde chiffrée et fait d’abord une copie de l’état actuel (les cinq dernières sont conservées dans le dossier `Backups`). Les sauvegardes des versions précédentes restent lisibles.

**Sauvegarde automatique chaque semaine** copie les mêmes données dans `Backups/Auto` et garde les cinq dernières. Ces copies ne sont pas protégées par un mot de passe, car rriSwitcher n’en stocke aucun. Elles ne sont pas faites tant que le stockage est verrouillé ou chiffré.

## Sécurité et confort

- **Confirmer avant de changer de compte** demande une validation avant la fermeture et la relance du lanceur.
- **Verrouillage automatique** verrouille le stockage après 5 minutes à 1 heure sans activité. Il exige un mot de passe de stockage défini dans le moteur ; sans mot de passe, il ne fait rien.
- **Copier le journal de support** place dans le presse-papiers le journal récent, avec les noms et identifiants de comptes remplacés par des alias.

## Dépannage

| Situation | Action |
| --- | --- |
| Le lanceur est introuvable | Depuis sa page, ouvrez **Réglages → Lanceurs** et sélectionnez son exécutable. |
| Un compte Epic apparaît dans l’autre édition | Regardez la mention Classique ou Aperçu sur la ligne. Le bouton indique dans quelle édition sa session peut être utilisée. |
| Une session a expiré | Reconnectez-vous au bon compte dans le lanceur, puis utilisez **Reconnecter** dans rriSwitcher. |
| La mise à jour ne s’installe pas | Quittez l’application et téléchargez l’exécutable depuis la page Releases. Placez-le dans un dossier où votre compte Windows peut écrire. |
| Aucune release n’apparaît sur GitHub | Le code source et les versions téléchargeables sont publiés séparément. Vous pouvez compiler le projet en suivant les étapes ci-dessous. |

## Compiler sur Windows

Installez la version de Go indiquée dans [go.mod](go.mod). Depuis la racine du dépôt, lancez **Build.cmd**. Le script crée l’archive des sources embarquées puis produit **rriSwitcher.exe**.

```powershell
go run ./cmd/sourcebundle
go test -tags production ./...
go build -trimpath -tags production -ldflags "-s -w -H=windowsgui" -o rriSwitcher.exe ./cmd/relais
```

## Publier une version

Pour les mainteneurs, **Publier.cmd** ouvre l’assistant de release. Connectez GitHub CLI avec `gh auth login`, sélectionnez `rri999/rriSwitcher` et indiquez la version ainsi que les nouveautés. Le mode essai permet de vérifier la préparation avant publication. Une release destinée aux utilisateurs doit contenir l’exécutable, son empreinte SHA-256 et les sources correspondantes.

## Vérifications de développement

- `go vet -tags production ./...` et `go test -tags production ./...` (Windows, Go 1.27).
- `node --test "tests/js/*.test.mjs"` teste les modules purs de l’interface.
- `node tests/ui/smoke.mjs` pilote l’interface dans Chromium avec un faux moteur (`npm i playwright` au préalable).
- L’intégration continue (`.github/workflows/ci.yml`) exécute ces étapes et liste, à titre indicatif, le code mort avec `deadcode`.
- `Publier.ps1` modifie `releaseId` et la liste des nouveautés dans `cmd/relais/ui/app.js` : conservez-les dans ce fichier.

## Sources et contact

L’archive des sources est accessible depuis **Réglages → À propos**. Les scripts **Build.ps1** et **Publier.ps1** servent à compiler et préparer une release. La licence est dans [LICENSE](LICENSE). Pour afficher un contact Discord, renseignez `DiscordContact` dans `internal/relaisui/about.go`, puis recompilez.
