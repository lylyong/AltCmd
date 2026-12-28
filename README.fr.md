# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd est un utilitaire Windows résident dans la zone de notification qui associe des raccourcis avec Alt à des actions courantes de développement.

Version actuelle : **1.5.4**

## Notes de version

- **1.5.4** : correction des touches liées encore interceptées après activation manuelle du mode jeu ; les raccourcis reprennent lorsque le mode jeu est désactivé.
- **1.5.3** : correction du changement de fenêtre dans une application ; toutes les fenêtres sélectionnables de l’application active défilent désormais dans un ordre stable.
- **1.5.1** : ajout des liens vers la page du projet et le profil de l’auteur dans le menu de notification.
- **1.5.0** : ajout du chinois simplifié et traditionnel, de l’anglais, du japonais, du français et de l’allemand à l’interface des paramètres ; amélioration du script de compilation pour synchroniser les numéros de version des README traduits.
- **1.4.0** : ajout de la recherche de mises à jour et d’une notification lorsqu’une nouvelle version est disponible.
- **1.3.0** : ajout du raccourci `Alt+N` pour créer un élément ; les anciennes configurations sont mises à niveau avec les raccourcis par défaut manquants.
- **1.2.3** : ajout de l’affichage et de la suppression des jeux dans les paramètres ; la fenêtre À propos permet de copier le numéro du groupe QQ et d’ouvrir la page du projet.
- **1.2.2** : ajout d’un lien cliquable vers le groupe QQ dans la fenêtre À propos.
- **1.2.1** : ajout de jeux à la liste depuis les paramètres ; les raccourcis sont suspendus lorsqu’un jeu répertorié est au premier plan.
- **1.2.0** : ajout du raccourci `Alt+R` pour actualiser et centralisation de la gestion de la version de l’application.
- **1.1.0** : correction du comportement du menu Windows lorsque la touche Alt est pressée seule et du basculement d’activation des raccourcis.
- **1.0.2** : ajout d’une entrée À propos au menu de notification.
- **1.0.1** : amélioration de la compilation et du déploiement pour éviter l’ouverture d’une console au démarrage ; la console de suivi ne s’affiche qu’à la demande.
- **1.0.0** : première version stable, avec fonctionnement dans la zone de notification, raccourcis, configuration et démarrage à la connexion.

Remarque : l’historique du dépôt ne contient pas de changement distinct pour la version **1.5.2**.

## Fonctionnalités

- **Interface multilingue :** chinois simplifié et traditionnel, anglais, japonais, français et allemand. Par défaut, la langue d’affichage de Windows est utilisée ; le choix manuel se fait dans **Paramètres**.
- **Menu de notification :** clic droit sur l’icône pour ouvrir les paramètres, activer le mode jeu ou le démarrage à la connexion, afficher la console de suivi, recharger la configuration, rechercher des mises à jour, afficher À propos, ouvrir la page du projet ou le profil de l’auteur, ou quitter.
- **Paramètres des raccourcis :** consulter, modifier, activer/désactiver et supprimer les raccourcis existants, ainsi que gérer la liste des jeux. Les modifications sont appliquées à l’enregistrement.
- **Mode jeu :** suspend les raccourcis lorsqu’un processus de jeu répertorié est au premier plan. L’ajout d’un exécutable de jeu active automatiquement ce mode.
- **Configuration JSON :** personnalisez les combinaisons et les actions dans le fichier de configuration.

## Raccourcis par défaut

| Raccourci | Action |
| --- | --- |
| `Alt+C` | Copier : essaie `WM_COPY`, puis utilise `Ctrl+C` en cas d’échec |
| `Alt+F` | `Ctrl+F` (rechercher) |
| `Alt+R` | `Ctrl+R` (actualiser / recharger) |
| `Alt+V` | Coller : essaie `WM_PASTE`, puis utilise `Ctrl+V` en cas d’échec |
| `Alt+X`, `Alt+Z`, `Alt+S`, `Alt+A` | Couper, annuler, enregistrer, tout sélectionner |
| `Alt+N`, `Alt+T`, `Alt+W` | Nouveau, nouvel onglet, fermer l’onglet |
| `Alt+Q` | `Alt+F4` |
| `Alt+Backtick` | Parcourir les autres fenêtres de l’application active |

## Exécution et compilation

Go 1.23 ou ultérieur est requis pour lancer le code source :

```powershell
go mod tidy
go run .
```

Pour compiler l’application graphique Windows :

```powershell
.\build.ps1
```

Le fichier généré est `AltCmd-<VERSION>.exe`. La première compilation nécessite une connexion Internet pour télécharger l’outil de génération de ressources Windows épinglé.

## Installation et démarrage à la connexion

Lancez `AltCmd-<VERSION>.exe` pour installer l’application dans `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`, configurer son démarrage à la connexion de l’utilisateur actuel et l’exécuter. Vous pouvez aussi lancer `.\deploy.ps1` dans PowerShell. Pour désinstaller tout en conservant la configuration :

```powershell
.\deploy.ps1 -Uninstall
```

Go n’est pas requis pour exécuter le programme compilé. Go 1.23 prend en charge Windows 10 / Windows Server 2016 et les versions ultérieures.

## Configuration

Le fichier est créé au premier démarrage dans `AltCmd\config.json` sous `os.UserConfigDir()` ; sous Windows, il se trouve généralement dans `%APPDATA%\AltCmd\config.json`.

La valeur `language` peut être `""` (langue du système), `"en"`, `"zh-CN"`, `"zh-TW"`, `"ja"`, `"fr"` ou `"de"`. Il est recommandé de choisir la langue dans la fenêtre **Paramètres**.

Les paramètres des raccourcis acceptent uniquement `Alt+touche` et permettent de modifier ou supprimer les entrées existantes, mais pas d’en ajouter. Une entrée `enabled: false` n’est ni enregistrée ni exécutée. **Vérifier les conflits** vérifie les raccourcis globaux Windows ; Windows ne révèle pas l’application propriétaire et la vérification ne détecte pas les raccourcis internes aux applications ni les autres hooks clavier de bas niveau.

Après une modification manuelle du JSON, sélectionnez **Recharger la configuration** dans le menu de notification. **Enregistrer et appliquer** dans la fenêtre des paramètres applique immédiatement les changements.

`switch_window` parcourt les fenêtres de premier niveau appartenant à l’application au premier plan ; il ne remplace pas le `Alt+Tab` global.

## Faux positifs de Windows Defender et environnement de développement

Le script de compilation actuel ne signe pas l’exécutable avec Authenticode. AltCmd s’enregistre aussi pour démarrer à la connexion en écrivant dans la clé `HKCU\...\Run` de l’utilisateur. Cette combinaison peut déclencher des alertes comportementales telles que `Behavior:Win32/Persistence.A!ml` sur la version actuelle non signée ; une telle alerte est donc possible et attendue, sans prouver à elle seule une infection ni un faux positif.

AltCmd est un logiciel libre, mais un logiciel libre peut être signé. Le projet n’a actuellement pas configuré la signature de ses versions publiées. La [SignPath Foundation](https://signpath.org/) propose gratuitement la signature de code aux projets libres éligibles, après examen de leur demande ; AltCmd n’utilise pas encore ce service. Une signature aide à vérifier l’éditeur et l’intégrité du fichier, mais ne garantit pas l’absence d’alertes Defender et ne remplace pas l’analyse de sécurité.

Par défaut, le fichier `AltCmd-<VERSION>.exe` est créé à la racine du projet. Au premier lancement et avec `.\deploy.ps1`, l’application est également copiée vers `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`. Le démarrage à la connexion utilise cette copie installée.

En cas d’alerte Defender :

- Consultez la détection et le chemin du fichier concerné dans l’**Historique de protection** de Sécurité Windows. Vérifiez qu’il provient de la page GitHub Release officielle ou que vous l’avez compilé vous-même depuis une source fiable.
- Mettez à jour les renseignements de sécurité Defender et relancez une analyse. Si la source est fiable mais que la détection persiste, soumettez le fichier à [Microsoft Security Intelligence pour analyse](https://www.microsoft.com/en-us/wdsi/filesubmission). Récupérez-le depuis la source officielle ou recompilez-le après l’analyse de Microsoft ou la mise à jour des détections.
- N’exécutez pas un fichier dont l’origine n’est pas vérifiable. Ne désactivez pas la protection et n’excluez pas tout le projet ou le répertoire d’installation pour faire disparaître l’alerte.

Pour séparer les artefacts locaux du code source, indiquez un répertoire de sortie dédié :

```powershell
.\build.ps1 -OutputPath "$env:TEMP\AltCmd-dev-build\AltCmd.exe"
```

Le script crée le répertoire de sortie indiqué. Analysez les fichiers quel que soit leur emplacement ; AltCmd et son script de déploiement ne modifient pas automatiquement les paramètres Defender.

## Remarques

- Si une application ne prend pas en charge `WM_COPY` ou `WM_PASTE`, AltCmd utilise la saisie clavier.
- Dans un terminal, le repli de copie vers `Ctrl+C` peut interrompre le processus.
- L’envoi de touches à une fenêtre élevée peut nécessiter l’exécution d’AltCmd en tant qu’administrateur.

## Licence

Ce projet est distribué sous la [licence MIT](LICENSE).
