# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd ist ein Windows-Tool im Infobereich, das häufig verwendete Alt-Tastenkombinationen auf typische Entwicklungsaktionen abbildet.

Aktuelle Version: **1.5.4**

## Versionshinweise

- **1.5.4**: Belegungstasten werden nach manueller Aktivierung des Spielmodus nicht mehr abgefangen; Tastenkombinationen werden nach Deaktivierung des Spielmodus wiederhergestellt.
- **1.5.3**: Fensterwechsel innerhalb einer Anwendung korrigiert; alle wechselbaren Fenster der aktuellen Anwendung werden jetzt in einer stabilen Reihenfolge durchlaufen.
- **1.5.1**: Links zur Projektseite und zum Autorenprofil im Infobereich-Menü hinzugefügt.
- **1.5.0**: Einstellungsoberfläche um vereinfachtes und traditionelles Chinesisch, Englisch, Japanisch, Französisch und Deutsch erweitert; Buildskript verbessert, damit die Versionsnummern in den übersetzten READMEs synchronisiert werden.
- **1.4.0**: Suche nach Updates hinzugefügt; bei einer neuen Version wird eine Benachrichtigung angezeigt.
- **1.3.0**: `Alt+N` zum Erstellen eines neuen Elements hinzugefügt; ältere Konfigurationen werden um fehlende Standard-Tastenkombinationen ergänzt.
- **1.2.3**: Anzeige und Entfernen von Spielen in den Einstellungen hinzugefügt; im Infofenster kann die QQ-Gruppennummer kopiert und die Projektseite geöffnet werden.
- **1.2.2**: Anklickbaren QQ-Gruppenlink im Infofenster hinzugefügt.
- **1.2.1**: Spiele können über die Einstellungen zur Prozessliste hinzugefügt werden; Tastenkombinationen werden pausiert, solange ein gelistetes Spiel im Vordergrund ist.
- **1.2.0**: `Alt+R` zum Aktualisieren hinzugefügt und die Versionsverwaltung der Anwendung zentralisiert.
- **1.1.0**: Verhalten des Windows-Menüs bei allein gedrückter Alt-Taste und Umschalten der Tastenkombinationen korrigiert.
- **1.0.2**: Infoeintrag zum Infobereich-Menü hinzugefügt.
- **1.0.1**: Build und Bereitstellung verbessert, sodass beim Start keine Konsole erscheint; die Protokollkonsole wird nur bei Bedarf angezeigt.
- **1.0.0**: Erste stabile Version mit Infobereichbetrieb, Tastenkombinationen, Konfiguration und Autostart bei der Anmeldung.

Hinweis: Die Repository-Historie enthält keine eigenständigen Änderungen für **1.5.2**.

## Funktionen

- **Mehrsprachige Oberfläche:** Vereinfachtes und traditionelles Chinesisch, Englisch, Japanisch, Französisch und Deutsch. Standardmäßig wird die Windows-Anzeigesprache verwendet; in **Einstellungen** kann eine Sprache manuell ausgewählt werden.
- **Infobereich-Menü:** Rechtsklick auf das Symbol öffnet die Einstellungen und bietet Spielmodus, Autostart bei der Anmeldung, Protokollkonsole, Konfiguration neu laden, Updates suchen, Info, Projektseite, Autorenprofil und Beenden.
- **Tastatureinstellungen:** Vorhandene Tastenkombinationen anzeigen, bearbeiten, aktivieren/deaktivieren und entfernen sowie die Spieleliste verwalten. Änderungen werden beim Speichern übernommen.
- **Spielmodus:** Pausiert Tastenkombinationen, wenn ein gelisteter Spielprozess im Vordergrund ist. Beim Hinzufügen einer Spiel-EXE wird der Spielmodus automatisch aktiviert.
- **JSON-Konfiguration:** Tastenkombinationen und Aktionen können in der Konfigurationsdatei angepasst werden.

## Standard-Tastenkombinationen

| Tastenkombination | Aktion |
| --- | --- |
| `Alt+C` | Kopieren: zuerst `WM_COPY`, bei Fehler `Ctrl+C` |
| `Alt+F` | `Ctrl+F` (Suchen) |
| `Alt+R` | `Ctrl+R` (Aktualisieren / neu laden) |
| `Alt+V` | Einfügen: zuerst `WM_PASTE`, bei Fehler `Ctrl+V` |
| `Alt+X`, `Alt+Z`, `Alt+S`, `Alt+A` | Ausschneiden, Rückgängig, Speichern, Alles auswählen |
| `Alt+N`, `Alt+T`, `Alt+W` | Neu, neuer Tab, Tab schließen |
| `Alt+Q` | `Alt+F4` |
| `Alt+Backtick` | Zwischen weiteren Fenstern der aktuellen Anwendung wechseln |

## Ausführen und Erstellen

Für die Ausführung aus dem Quellcode wird Go 1.23 oder neuer benötigt:

```powershell
go mod tidy
go run .
```

Windows-GUI-Anwendung erstellen:

```powershell
.\build.ps1
```

Die Ausgabe heißt `AltCmd-<VERSION>.exe`. Beim ersten Build wird eine festgelegte Version des Windows-Ressourcengenerators heruntergeladen; dafür ist eine Internetverbindung erforderlich.

## Installation und Autostart

Starten Sie `AltCmd-<VERSION>.exe`, um das Programm unter `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe` zu installieren, den Autostart für den aktuellen Benutzer einzurichten und die installierte Anwendung auszuführen. Alternativ kann `.\deploy.ps1` in PowerShell gestartet werden. Deinstallation bei Erhalt der Benutzereinstellungen:

```powershell
.\deploy.ps1 -Uninstall
```

Zum Ausführen der erstellten EXE ist Go nicht erforderlich. Go 1.23 unterstützt mindestens Windows 10 / Windows Server 2016.

## Konfiguration

Die Datei wird beim ersten Start unter `AltCmd\config.json` im Verzeichnis von `os.UserConfigDir()` erstellt. Unter Windows ist dies normalerweise `%APPDATA%\AltCmd\config.json`.

Für `language` sind `""` (Systemstandard), `"en"`, `"zh-CN"`, `"zh-TW"`, `"ja"`, `"fr"` und `"de"` verfügbar. Die Sprache sollte im Fenster **Einstellungen** geändert werden.

Die Tastatureinstellungen unterstützen nur `Alt+Taste` und können vorhandene Einträge bearbeiten oder entfernen, aber keine neuen hinzufügen. Ein Eintrag mit `enabled: false` wird weder registriert noch ausgeführt. **Konflikte prüfen** prüft globale Windows-Tastenkombinationen. Windows zeigt nicht an, welche Anwendung eine Kombination belegt; anwendungsinterne Kombinationen und andere Low-Level-Tastatur-Hooks werden ebenfalls nicht erkannt.

Nach manuellen JSON-Änderungen wählen Sie im Infobereich-Menü **Konfiguration neu laden**. **Speichern und anwenden** im Einstellungsfenster übernimmt Änderungen sofort.

`switch_window` wechselt zwischen den Top-Level-Fenstern der Anwendung im Vordergrund und ist kein systemweiter Ersatz für `Alt+Tab`.

## Windows-Defender-Fehlalarme und Entwicklungsumgebung

Das aktuelle Build-Skript versieht die ausführbare Datei nicht mit einer Authenticode-Signatur. AltCmd richtet außerdem den Autostart bei der Anmeldung ein, indem es in den `HKCU\...\Run`-Registrierungsschlüssel des aktuellen Benutzers schreibt. Bei diesem derzeit unsignierten Build sind deshalb verhaltensbasierte Warnungen wie `Behavior:Win32/Persistence.A!ml` möglich und erwartbar. Eine solche Warnung beweist für sich genommen weder eine Infektion noch einen Fehlalarm.

AltCmd ist Open-Source-Software, aber auch Open-Source-Software kann signiert werden. Für veröffentlichte Versionen ist derzeit keine Signatur eingerichtet. Die [SignPath Foundation](https://signpath.org/) bietet berechtigten Open-Source-Projekten nach Antrag und Prüfung kostenlose Codesignierung an; AltCmd nutzt diesen Dienst aktuell noch nicht. Eine Signatur hilft, Herausgeber und Dateiintegrität zu prüfen, garantiert aber nicht, dass Defender keine Warnung mehr anzeigt, und ersetzt keine Sicherheitsprüfung.

Der Standard-Build `AltCmd-<VERSION>.exe` wird im Projektstammverzeichnis erstellt. Beim ersten Start und mit `.\deploy.ps1` wird das Programm zusätzlich nach `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe` kopiert. Für den Autostart bei der Anmeldung wird diese installierte Kopie verwendet.

Bei einer Defender-Warnung:

- Prüfen Sie Erkennung und betroffenen Dateipfad im Windows-Sicherheitscenter unter **Schutzverlauf**. Vergewissern Sie sich, dass die Datei aus dem offiziellen GitHub Release stammt oder von Ihnen aus einer vertrauenswürdigen Quelle erstellt wurde.
- Aktualisieren Sie die Defender-Sicherheitsinformationen und scannen Sie die Datei erneut. Wenn die Quelle vertrauenswürdig ist, die Erkennung aber bleibt, reichen Sie die Datei bei [Microsoft Security Intelligence zur Analyse ein](https://www.microsoft.com/en-us/wdsi/filesubmission). Laden Sie sie nach einer Microsoft-Prüfung oder aktualisierten Erkennung erneut aus der offiziellen Quelle herunter oder erstellen Sie sie neu.
- Führen Sie keine Datei aus, deren Herkunft Sie nicht überprüfen können. Deaktivieren Sie den Schutz nicht und schließen Sie nicht das gesamte Projekt oder Installationsverzeichnis aus, nur um die Warnung zu beseitigen.

Um lokale Build-Dateien vom Quellcode zu trennen, können Sie ein eigenes Ausgabeverzeichnis angeben:

```powershell
.\build.ps1 -OutputPath "$env:TEMP\AltCmd-dev-build\AltCmd.exe"
```

Das Build-Skript erstellt das angegebene Ausgabeverzeichnis. Scannen Sie Dateien unabhängig von ihrem Speicherort; AltCmd und das Bereitstellungsskript ändern Defender-Einstellungen nicht automatisch.

## Hinweise

- Anwendungen ohne Unterstützung für `WM_COPY` oder `WM_PASTE` verwenden die Tastatureingabe als Ersatz.
- In Terminalfenstern kann der Kopier-Fallback `Ctrl+C` einen Abbruch auslösen.
- Für Tastatureingaben in Fenster mit erhöhten Rechten muss AltCmd gegebenenfalls ebenfalls als Administrator ausgeführt werden.

## Lizenz

Dieses Projekt steht unter der [MIT-Lizenz](LICENSE).
