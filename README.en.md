# AltCmd

[简体中文](README.md) | [繁體中文](README.zh-TW.md) | [English](README.en.md) | [日本語](README.ja.md) | [Français](README.fr.md) | [Deutsch](README.de.md)

AltCmd is a Windows system-tray utility that maps familiar Alt-based shortcuts to common development actions.

Current version: **1.5.4**

## Release notes

- **1.5.4**: Fixed bound keys remaining intercepted after game mode is enabled manually; shortcut mappings resume when game mode is disabled.
- **1.5.3**: Fixed in-app window switching to cycle through all switchable windows of the current application in a stable order.
- **1.5.1**: Added project and author homepage links to the tray menu.
- **1.5.0**: Added Simplified Chinese, Traditional Chinese, English, Japanese, French, and German to the settings UI; improved the build script to sync version numbers across localized READMEs.
- **1.4.0**: Added update checks and notifications for new versions.
- **1.3.0**: Added the `Alt+N` new-item shortcut; older configurations are upgraded with any missing default shortcuts.
- **1.2.3**: Added viewing and removing game processes in Settings; the About window can copy the QQ group number and open the project homepage.
- **1.2.2**: Added a clickable QQ group link to the About window.
- **1.2.1**: Added games to the process list from Settings, suspending shortcut mappings while a listed game is in the foreground.
- **1.2.0**: Added the `Alt+R` refresh shortcut and centralized application version management.
- **1.1.0**: Fixed Windows menu behavior when Alt is pressed by itself and fixed shortcut enable/disable toggling.
- **1.0.2**: Added an About item to the tray menu.
- **1.0.1**: Improved building and deployment so no console appears at startup; the trace console is shown only on demand.
- **1.0.0**: First stable release, with system-tray operation, shortcut mapping, configuration, and run-at-sign-in support.

Note: The repository history contains no distinct changes for **1.5.2**.

## Features

- **Localized UI:** Simplified Chinese, Traditional Chinese, English, Japanese, French, and German. The default follows the Windows display language; choose another language in **Settings**.
- **System tray:** Right-click the tray icon to open **Settings**, toggle game mode and startup behavior, show or hide the trace console, reload configuration, check for updates, view About information, open the project or author's homepage, or exit.

- **Settings UI:** View, edit, enable or disable, and remove existing shortcuts; choose the interface language and configure other options. Changes take effect when saved. The UI uses built-in Windows controls and has no additional GUI dependencies. Supported on Windows 10 and 11.
- **Game mode:** When enabled manually from the tray, AltCmd releases all bound keys and passes their original keyboard events to the foreground application. Add a game's `.exe` from the Settings window to add its process name and automatically enable game mode.
- **JSON configuration:** Customize shortcut combinations and actions in a JSON configuration file.
- **Run at sign-in:** Configure startup behavior in the settings file or toggle it from the tray menu.

## Default shortcuts

- `Alt+C` -> Copy: tries `WM_COPY` first, then falls back to `Ctrl+C`
- `Alt+F` -> `Ctrl+F` (Find)
- `Alt+R` -> `Ctrl+R` (Refresh/reload)
- `Alt+V` -> Paste: tries `WM_PASTE` first, then falls back to `Ctrl+V`
- `Alt+X` -> `Ctrl+X`
- `Alt+Z` -> `Ctrl+Z`
- `Alt+S` -> `Ctrl+S`
- `Alt+A` -> `Ctrl+A`
- `Alt+N` -> `Ctrl+N` (New)
- `Alt+T` -> `Ctrl+T`
- `Alt+W` -> `Ctrl+W`
- `Alt+Q` -> `Alt+F4`
- `Alt+Backtick` -> Cycle through other windows belonging to the foreground application

## Run from source

```powershell
go mod tidy
go run .
```

AltCmd runs in the system tray; the console is used for logs. The tray menu's **Show trace console** option displays or hides the log window and is disabled by default. This setting is saved in the user configuration. If AltCmd was launched from an existing terminal, hiding the trace console only detaches AltCmd from that terminal; it does not hide or close the terminal window.

The trace console runs in a separate process. Closing its window does not exit AltCmd. You can also close or reopen it from the tray menu. Logs are written to `AltCmd.log` in the user configuration directory.

## Build

```powershell
.\build.ps1
```

The Windows GUI subsystem prevents a console window from appearing at startup. The trace console is opened only when explicitly enabled from the tray menu. The script reads `VERSION`, generates the application and Windows file-property version information, and outputs `AltCmd-<VERSION>.exe`. The first build downloads a pinned Windows resource generator. Use `.\build.ps1 -OutputPath "$env:TEMP\AltCmd.exe"` to choose a different output path.

## Install and run at sign-in

Run `AltCmd-<VERSION>.exe` directly to deploy without Go or the deployment script. On first launch, AltCmd creates the user configuration, installs itself to the stable path `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`, enables run-at-sign-in for the current user, and starts the installed application. Auto-start is enabled by default and can be disabled from the tray menu. The trace console is hidden by default.

Alternatively, run this script from the project directory in Windows PowerShell:

```powershell
.\deploy.ps1
```

The script checks the Windows and Go versions, creates a versioned `AltCmd-<VERSION>.exe` in the project directory, then installs it as `AltCmd.exe` in `%LOCALAPPDATA%\Programs\AltCmd`, configures it to run when the current user signs in, and launches it.
On redeployment, the script first closes an AltCmd instance running from that install path, then replaces and launches the new version. Instances running from other paths are left alone. Uninstalling also stops the installed instance first.

- **Build requirements:** Go 1.23 or later must be installed on the build machine; the build and deployment scripts check the Go version. The first build requires an internet connection to download the pinned Windows resource generator.
- **Runtime requirements:** The generated `AltCmd-<VERSION>.exe` is self-contained; the target computer does not need Go installed. The installed executable keeps the stable name `AltCmd.exe`.
- **Windows support:** Go 1.23 officially supports Windows 10 / Windows Server 2016 and later. Accordingly, the deployment script only allows installation on these versions or later. Older Windows versions are outside the supported range of this toolchain.

Not requiring Go at runtime does not mean AltCmd runs on every older Windows version. Runtime Windows support is still limited by the Go toolchain used to build it.

To uninstall AltCmd and remove its startup entry while keeping user configuration:

```powershell
.\deploy.ps1 -Uninstall
```

AltCmd is an interactive desktop application that needs access to the current user's desktop and displays a tray icon. It therefore uses the current user's `HKCU\...\Run` registry entry to start at sign-in; the same method works on Windows 10 and 11. Windows services run in a non-interactive session and are not suitable for tray applications or a replacement for starting after user sign-in.

## Windows Defender false positives and developer setup

The current build script does not Authenticode-sign the executable. AltCmd does register itself to run at sign-in by writing to the current user's `HKCU\...\Run` key. Because of this combination, behavior-based alerts such as `Behavior:Win32/Persistence.A!ml` are an expected possibility for the current unsigned build; the alert does not by itself mean the app is infected, but it also does not prove a false positive.

AltCmd is open source, but open-source software can still be signed. The project does not currently have release signing configured. The [SignPath Foundation](https://signpath.org/) offers free code signing for eligible open-source projects, subject to application and approval; AltCmd is not currently integrated with the service. A signature helps establish publisher and file integrity, but cannot guarantee that Defender will stop alerting or replace security review.

The default build output is `AltCmd-<VERSION>.exe` in the project root. First-run installation and `.\deploy.ps1` also copy the app to `%LOCALAPPDATA%\Programs\AltCmd\AltCmd.exe`; run-at-sign-in uses this installed copy.

If Defender alerts:

- Review the detection and affected file path in Windows Security **Protection history**. Confirm that the file came from the project's official GitHub Release or was built by you from trusted source.
- Update Defender security intelligence and scan the file again. If the source is trusted but the detection persists, submit it to [Microsoft Security Intelligence for analysis](https://www.microsoft.com/en-us/wdsi/filesubmission). After Microsoft reviews the file or updates detection, obtain it again from the official source or rebuild it.
- Do not run a file whose origin you cannot verify. Do not disable protection or exclude the entire project or install directory just to dismiss the alert.

To keep local build output separate from source, specify a dedicated directory:

```powershell
.\build.ps1 -OutputPath "$env:TEMP\AltCmd-dev-build\AltCmd.exe"
```

The build script creates the output directory. Scan files regardless of their location; AltCmd and its deployment script do not change Defender settings.

## Configuration

AltCmd uses `os.UserConfigDir()`. On Windows, the configuration file is typically located at:

`C:\Users\<username>\AppData\Roaming\AltCmd\config.json`

The file is created automatically on first launch. Example:

```json
{
	"config_version": 3,
	"game_mode_enabled": false,
	"auto_start": true,
	"show_console": false,
	"language": "",
	"game_processes": [
		"valorant.exe",
		"cs2.exe"
	],
	"hotkeys": [
		{ "combo": "Alt+C", "action": "copy", "enabled": true },
		{ "combo": "Alt+F", "action": "find", "enabled": true },
		{ "combo": "Alt+V", "action": "paste", "enabled": true },
		{ "combo": "Alt+X", "action": "cut", "enabled": true },
		{ "combo": "Alt+Z", "action": "undo", "enabled": true },
		{ "combo": "Alt+S", "action": "save", "enabled": true },
		{ "combo": "Alt+A", "action": "select_all", "enabled": true },
		{ "combo": "Alt+N", "action": "new", "enabled": true },
		{ "combo": "Alt+T", "action": "new_tab", "enabled": true },
		{ "combo": "Alt+W", "action": "close_tab", "enabled": true },
		{ "combo": "Alt+Q", "action": "close_window", "enabled": true },
		{ "combo": "Alt+BACKTICK", "action": "switch_window", "enabled": true }
	]
}
```

Supported `action` values:

- `copy`
- `find`
- `refresh`
- `paste`
- `cut`
- `undo`
- `save`
- `select_all`
- `new`
- `new_tab`
- `close_tab`
- `close_window`
- `switch_window`

Examples of `combo` values:

- `Alt+C`
- `Alt+F4`
- `Alt+BACKTICK`

The **Settings** window currently accepts only `Alt+key` combinations and can only edit or remove existing shortcuts; it does not add shortcuts. Choose **System default** or a language manually at the bottom of the window. The selection is saved in the `language` configuration field; an empty string follows the Windows display language. `enabled` is a mutually exclusive Boolean state: `true` enables a shortcut and `false` disables it. Disabled shortcuts are not registered or executed. Select **Check conflicts** to check for conflicts with Windows registered global hotkeys and mark results in the list. Windows does not provide an API to identify which process registered a hotkey. The probe also cannot detect shortcuts handled internally by applications or conflicts with other low-level keyboard hooks. An unavailable probe result does not necessarily mean that a shortcut is invalid or in conflict.

On first launch, older configurations are upgraded automatically: enabled `Alt+F`, `Alt+R`, and `Alt+N` shortcuts are added when no mappings exist. Existing mappings for those shortcuts are preserved.

After editing the JSON file manually, select **Reload configuration** from the tray menu to apply the changes. In the settings window, select **Save and apply** to save and apply changes immediately.

The Settings window shows the current game process list and lets you add or remove entries. Adding a game automatically enables game mode. When game mode is enabled manually from the tray, all bound Alt shortcuts are released and passed through unchanged; disabling game mode restores mappings. The list is saved in the user configuration.

`switch_window` cycles through top-level windows owned by the foreground application. It is similar to switching between windows within an application on macOS, but it is not a system-wide replacement for `Alt+Tab`.

## Startup behavior

- When `auto_start=true`, AltCmd creates this registry value:
  `HKCU\Software\Microsoft\Windows\CurrentVersion\Run\AltCmd`
- When `auto_start=false`, AltCmd removes that value.

## Notes

- Some applications do not support `WM_COPY` or `WM_PASTE`; AltCmd falls back to keyboard input.
- In terminal windows, the `Ctrl+C` copy fallback may trigger an interrupt.
- Sending keystrokes to an elevated window may require running AltCmd as administrator.

## License

This project is licensed under the [MIT License](LICENSE).
