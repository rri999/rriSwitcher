<h1 align="center">rriSwitcher</h1>
<p align="center">Switch between your Epic Games, Steam and Riot Games accounts on Windows.</p>
<p align="center">
  <a href="https://github.com/rri999/rriSwitcher/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/rri999/rriSwitcher?label=release"></a>
  <a href="https://github.com/rri999/rriSwitcher/releases"><img alt="Total release asset downloads" src="https://img.shields.io/github/downloads/rri999/rriSwitcher/total?label=downloads"></a>
  <a href="https://github.com/rri999/rriSwitcher/stargazers"><img alt="GitHub stars" src="https://img.shields.io/github/stars/rri999/rriSwitcher?style=flat"></a>
  <a href="https://github.com/rri999/rriSwitcher/actions/workflows/ci.yml"><img alt="Build status" src="https://github.com/rri999/rriSwitcher/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="Project license" src="https://img.shields.io/github/license/rri999/rriSwitcher"></a>
  <a href="https://discord.gg/rri999" onclick="window.navigator.clipboard.writeText('rri999'); return false;"><img alt="Discord contact" src="https://img.shields.io/badge/Discord-rri999-blue"></a>></a>
</p>

<p align="center"><a href="https://github.com/rri999/rriSwitcher/releases">Download for Windows x64</a> · <a href="#english">English guide</a> · <a href="#français">Guide en français</a></p>

| Switch accounts · Changer de compte | Settings · Réglages |
| :---: | :---: |
| [![Epic Games account list](docs/epic-comptes.png)](docs/epic-comptes.png) | [![Application settings](docs/reglages.png)](docs/reglages.png) |

| Custom profile · Fiche personnalisée | Switching Riot accounts · Bascule de compte Riot |
| :---: | :---: |
| [![Custom profile · Fiche personnalisée](docs/account-profile.png)](docs/account-profile.png) | [![Switching Riot accounts · Bascule de compte Riot](docs/account-switch.png)](docs/account-switch.png) |

| Tag search · Recherche par étiquette | OLED theme · Thème OLED | Backup and restore · Sauvegarde et restauration |
| :---: | :---: | :---: |
| [![Tag search · Recherche par étiquette](docs/tag-search.png)](docs/tag-search.png) | [![OLED theme · Thème OLED](docs/themes.png)](docs/themes.png) | [![Backup and restore · Sauvegarde et restauration](docs/backup-restore.png)](docs/backup-restore.png) |

## English

rriSwitcher is a portable account switcher for **Windows x64**, based on [TcNo Account Switcher](https://github.com/TCNOco/TcNo-Acc-Switcher). Select a platform and click **Use** next to the account you want.

[Supported launchers](#add-and-switch-accounts) · [Backups](#back-up-and-restore) · [Troubleshooting](#troubleshooting) · [Build from source](#build-and-license)

### Quick start

1. Download **rriSwitcher.exe** from **Assets** on the [releases page](https://github.com/rri999/rriSwitcher/releases). This is the only file you need.
2. Move it to the folder where you want to keep it and double-click it.
3. On first launch the app opens in English. Follow the walkthrough or select **Skip**. You can replay it or change the language under **Settings → General**.

<details>
<summary>Optional · Verify your download with SHA256SUMS.txt</summary>

Open PowerShell in the folder containing the executable and run:

```powershell
Get-FileHash -Algorithm SHA256 .\rriSwitcher.exe
```

Compare the result with the entry for your executable in the same release’s `SHA256SUMS.txt`. The two values should match.

</details>

### Add and switch accounts

| Platform | How to add your accounts |
| --- | --- |
| Epic Games Classic | Sign in with **Remember me** enabled, select Classic in rriSwitcher and save the profile. |
| Epic Games Preview | Select Preview, sign in through that launcher and confirm the detected account. |
| Steam | Accounts remembered by the Steam client appear automatically. |
| Riot Games | Sign in to Riot Client, then save the current session from the Riot Games page. |

Before saving an Epic or Riot session, check the platform and account name shown. Refresh the session for a recognized account. If the launcher only provides an ID for a new profile, check which account is open and enter its name. You can cancel a switch until rriSwitcher starts writing the session. If the launcher has already closed, it may stay closed.

### Epic Games launcher editions

Classic and Preview share an account list. Each session belongs to the edition that saved it. If you have saved the same account in both, the row shows the selected edition. rriSwitcher remembers your selection. Accounts carried over from version 3.6 are listed under Preview.

To save a Classic session, close Preview if it is running, sign in to Classic with **Remember me** enabled and save the account in rriSwitcher. For a custom launcher location, select its executable under **Settings → Launchers** from that edition’s page. Classic uses the **Epic Games (Legacy)** profile from TcNo 4.0.9.

### Customize and find accounts

Click a portrait to change the picture, background gradient, notes and tags. You can restore the default portrait. Click a tag to filter that platform’s list or edit the tag color. Search covers names, notes, launchers and tags. Returning from a profile restores your place in the list.

### System tray, storage and appearance

Tray mode is enabled by default. Closing the window keeps the app near the Windows clock. Choose **Quit** from the tray icon to exit, or disable tray mode under **Settings → General** to exit when you close the window. With Windows startup enabled, rriSwitcher starts hidden if tray mode is on and opens a window otherwise.

**Settings → General** shows local data and graphics cache sizes. Clearing the cache may leave files currently in use. **Appearance** offers four themes and a reduced-motion option.

![rriSwitcher settings](docs/reglages.png)

### Back up and restore

Under **Settings → General**, you can export Epic Games Classic, Epic Games Preview and Riot sessions, together with your notes, tags, account appearance and preferences. For Steam, rriSwitcher exports notes and appearance only. Steam manages its own sessions.

Enter a password before exporting to encrypt the backup with AES-256-GCM and PBKDF2-SHA256 (600,000 iterations). An export without a password contains readable session data. Keep it private. When importing an encrypted backup, enter its password. Before restoring, rriSwitcher copies the current state to `Backups` and keeps the latest five copies. Backups from earlier versions can also be imported.

Weekly automatic backup keeps the latest five copies in `Backups/Auto`. These copies are unencrypted. Automatic backups are skipped while storage is locked or encrypted.

### Security and support

- Enable switch confirmation to review the change before the launcher closes.
- Automatic locking can lock storage after five minutes to one hour of inactivity. Set a storage password in the engine to use it.
- Copy the support log to share recent activity with account names and IDs replaced by aliases.

### Troubleshooting

| Issue | What to do |
| --- | --- |
| Launcher missing | Open **Settings → Launchers** from its platform page and select its executable. |
| Epic account appears under the other edition | Check the edition shown on the account row and switch button. |
| Session expired | Sign in to that account in the launcher again, then reconnect it in rriSwitcher. |
| Update fails | Quit rriSwitcher, download the executable from Releases and place it in a folder your Windows account can write to. |
| No release available | Build from source using the instructions below. |

### Build and license

Install the Go version listed in [go.mod](go.mod), then run **Build.cmd** from the repository root. It bundles the sources and builds **rriSwitcher.exe**. You can export the sources for your running version under **Settings → About**. rriSwitcher is licensed under the [GPL](LICENSE).

## Français

Gestionnaire de comptes pour **Windows x64**, basé sur le moteur libre [TcNo Account Switcher](https://github.com/TCNOco/TcNo-Acc-Switcher).

[Téléchargements](https://github.com/rri999/rriSwitcher/releases) · [Code source](https://github.com/rri999/rriSwitcher) · [Licence GPL](LICENSE)

[Lanceurs compatibles](#lanceurs-compatibles) · [Sauvegardes](#sauvegarde-et-restauration) · [Dépannage](#dépannage) · [Compiler](#compiler-sur-windows)

### Démarrage rapide

1. Depuis la [page des versions](https://github.com/rri999/rriSwitcher/releases), téléchargez **rriSwitcher.exe** dans la rubrique **Assets** de la version souhaitée. Ce seul fichier suffit.
2. Placez-le dans le dossier où vous souhaitez le garder, puis double-cliquez dessus. L’application est portable.
3. Au premier lancement, l’application s’ouvre en anglais. Pour passer au français, choisissez **Français** dans **Settings → General → Language**. Suivez le tutoriel ou cliquez sur **Passer**. Vous pourrez le retrouver dans **Réglages → Général**.

<details>
<summary>Facultatif · Vérifier le téléchargement avec SHA256SUMS.txt</summary>

Ce fichier texte contient l’empreinte de l’exécutable publié. Pour vérifier votre copie, ouvrez PowerShell dans le dossier qui contient l’exécutable et lancez cette commande.

```powershell
Get-FileHash -Algorithm SHA256 .\rriSwitcher.exe
```

Comparez la valeur affichée avec celle de `rriSwitcher.exe` dans le fichier `SHA256SUMS.txt` de la même version. Les deux empreintes doivent être identiques.

</details>

### Lanceurs compatibles

| Plateforme | Comment retrouver ses comptes |
| --- | --- |
| Epic Games classique | Connectez-vous dans le client classique avec **Se souvenir de moi**, sélectionnez **Classique** dans rriSwitcher et enregistrez le profil. |
| Epic Games Aperçu | Choisissez **Aperçu**, connectez-vous dans ce lanceur et confirmez le compte détecté. |
| Steam | Les profils mémorisés dans le client Steam apparaissent automatiquement. |
| Riot Games | Connectez-vous dans Riot Client et enregistrez la session depuis la page Riot. |

rriSwitcher regroupe vos comptes Epic Games, Steam et Riot Games. Choisissez une plateforme, puis **Utiliser** à côté du compte souhaité.

### Compatibilité Epic Games

Sur la page **Epic Games**, choisissez **Classique** ou **Aperçu**. rriSwitcher mémorise ce choix et affiche une liste commune. Chaque session reste associée à son édition. Pour un compte enregistré dans les deux éditions, la ligne correspond à l’édition sélectionnée. Sur une installation existante, les comptes de la version 3.6 restent sous **Aperçu**.

Pour le lanceur classique, fermez l’autre édition si elle est ouverte, connectez-vous dans le client classique avec **Se souvenir de moi**, puis cliquez sur **Enregistrer** dans rriSwitcher. Saisissez un nom si le client fournit uniquement un identifiant. Si le client est installé ailleurs, ouvrez **Réglages → Lanceurs** depuis la page de l’édition concernée pour sélectionner son exécutable. Le mode classique reprend le profil **Epic Games (Legacy)** du moteur TcNo 4.0.9.

![Comptes Epic Games dans rriSwitcher](docs/epic-comptes.png)

### Premier compte

Ouvrez votre lanceur et connectez-vous. Dans rriSwitcher, choisissez la plateforme et enregistrez le compte si nécessaire. Pour Steam, les comptes mémorisés par le client apparaissent automatiquement. Pendant une bascule, vous pouvez annuler avant l’écriture de la session. Si la fermeture a déjà été envoyée, le lanceur peut rester fermé.

Avant d’enregistrer un compte Epic ou Riot, rriSwitcher affiche la plateforme et le pseudo disponible. Pour un profil reconnu, **Actualiser la session de ce compte** met à jour son enregistrement existant. Si le pseudo est indisponible pour un nouveau profil, vérifiez le compte ouvert dans le lanceur et saisissez son nom.

Cliquez sur le portrait pour ajouter une note et des étiquettes. Cliquez sur une étiquette pour filtrer les comptes de sa plateforme et modifier sa couleur. La recherche combine les mots du pseudo, de la note, du lanceur et des étiquettes.

### Personnaliser un compte

Ouvrez sa fiche depuis son portrait. Vous pouvez choisir une image personnelle, revenir au portrait proposé, régler le fond du compte et modifier les couleurs du dégradé. Les étiquettes servent aussi de filtres. En quittant la fiche, vous retrouvez votre place dans la liste.

### Mode tray

Dans **Réglages → Général**, le mode tray est activé par défaut. La croix masque rriSwitcher près de l’horloge. Utilisez **Quitter** dans le menu de son icône pour fermer le logiciel. Désactivez ce mode pour que la croix quitte directement rriSwitcher. Si **Démarrer avec Windows** est activé, rriSwitcher démarre masqué avec le mode tray activé et en fenêtre avec ce mode désactivé.

### Stockage et apparence

**Réglages → Général** indique la taille du dossier local et du cache graphique. Les fichiers de cache en cours d’utilisation peuvent rester sur le disque. **Apparence** propose quatre thèmes et une option pour réduire les animations.

![Fenêtre des réglages de rriSwitcher](docs/reglages.png)

### Sauvegarde et restauration

**Réglages → Général → Sauvegarde et restauration** exporte les sessions Epic Games, Epic Classique et Riot Games, ainsi que les notes, étiquettes, apparences et préférences (pour Steam, seules les notes et apparences de rriSwitcher sont incluses : ses sessions restent dans le client Steam). Saisissez un mot de passe avant d’exporter pour chiffrer le fichier (AES-256-GCM, clé dérivée par PBKDF2-SHA256, 600 000 itérations). Sans mot de passe, le fichier contient vos sessions en clair : gardez-le en lieu sûr. À l’import, rriSwitcher demande le mot de passe d’une sauvegarde chiffrée et fait d’abord une copie de l’état actuel (les cinq dernières sont conservées dans le dossier `Backups`). Les sauvegardes des versions précédentes restent lisibles.

**Sauvegarde automatique chaque semaine** copie les mêmes données dans `Backups/Auto` et garde les cinq dernières. Ces copies ne sont pas protégées par un mot de passe, car rriSwitcher n’en stocke aucun. Elles ne sont pas faites tant que le stockage est verrouillé ou chiffré.

### Sécurité et confort

- **Confirmer avant de changer de compte** demande une validation avant la fermeture et la relance du lanceur.
- **Verrouillage automatique** verrouille le stockage après 5 minutes à 1 heure sans activité. Il exige un mot de passe de stockage défini dans le moteur ; sans mot de passe, il ne fait rien.
- **Copier le journal de support** place dans le presse-papiers le journal récent, avec les noms et identifiants de comptes remplacés par des alias.

### Dépannage

| Situation | Action |
| --- | --- |
| Le lanceur est introuvable | Depuis sa page, ouvrez **Réglages → Lanceurs** et sélectionnez son exécutable. |
| Un compte Epic apparaît dans l’autre édition | Regardez la mention Classique ou Aperçu sur la ligne. Le bouton indique dans quelle édition sa session peut être utilisée. |
| Une session a expiré | Reconnectez-vous au bon compte dans le lanceur, puis utilisez **Reconnecter** dans rriSwitcher. |
| La mise à jour ne s’installe pas | Quittez l’application et téléchargez l’exécutable depuis la page Releases. Placez-le dans un dossier où votre compte Windows peut écrire. |
| Aucune release n’apparaît sur GitHub | Le code source et les versions téléchargeables sont publiés séparément. Vous pouvez compiler le projet en suivant les étapes ci-dessous. |

### Compiler sur Windows

Installez la version de Go indiquée dans [go.mod](go.mod), puis ouvrez **Build.cmd** à la racine du dépôt. Le script génère les sources embarquées et compile **rriSwitcher.exe**.

### Sources et licence

Dans **Réglages → À propos**, vous pouvez exporter les sources correspondant à votre version. rriSwitcher est distribué sous la [licence GPL](LICENSE).
