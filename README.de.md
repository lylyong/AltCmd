# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd ist ein Windows-Tool im Infobereich, das häufig verwendete Alt-Tastenkombinationen auf typische Entwicklungsaktionen abbildet.

Aktuelle Version: **1.4.0**

## Funktionen

- **Mehrsprachige Oberfläche:** Vereinfachtes und traditionelles Chinesisch, Englisch, Japanisch, Französisch und Deutsch. Standardmäßig wird die Windows-Anzeigesprache verwendet; in **Einstellungen** kann eine Sprache manuell ausgewählt werden.
- **Infobereich-Menü:** Rechtsklick auf das Symbol öffnet die Einstellungen und bietet Spielmodus, Autostart bei der Anmeldung, Protokollkonsole, Konfiguration neu laden, Updates suchen, Info und Beenden.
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

## Hinweise

- Anwendungen ohne Unterstützung für `WM_COPY` oder `WM_PASTE` verwenden die Tastatureingabe als Ersatz.
- In Terminalfenstern kann der Kopier-Fallback `Ctrl+C` einen Abbruch auslösen.
- Für Tastatureingaben in Fenster mit erhöhten Rechten muss AltCmd gegebenenfalls ebenfalls als Administrator ausgeführt werden.

## Lizenz

Dieses Projekt steht unter der [MIT-Lizenz](LICENSE).
