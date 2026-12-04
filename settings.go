package main

import (
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsBorder       = 0x00800000
	wsVScroll      = 0x00200000
	wsHScroll      = 0x00100000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimizeBox  = 0x00020000
	wsOverlapped   = wsCaption | wsSysMenu | wsMinimizeBox
	wsExClientEdge = 0x00000200

	esAutoHScroll = 0x00000080
	lbsNotify     = 0x00000001
	lbsHasStrings = 0x00000040
	cbsDropDown   = 0x00000002
	cbsHasStrings = 0x00000200
	bsAutoCheck   = 0x00000003

	lbAddString       = 0x0180
	lbResetContent    = 0x0184
	lbSetCurSel       = 0x0186
	lbGetCurSel       = 0x0188
	cbAddString       = 0x0143
	cbResetContent    = 0x014B
	cbSetCurSel       = 0x014E
	cbGetCurSel       = 0x0147
	bmGetCheck        = 0x00F0
	bmSetCheck        = 0x00F1
	bstChecked        = 1
	bnClicked         = 0
	lbnSelChange      = 1
	swShow            = 5
	mbOK              = 0x00000000
	mbYesNo           = 0x00000004
	idYes             = 6
	idNo              = 7
	mbIconError       = 0x00000010
	mbIconInformation = 0x00000040
	wmCtlColorStatic  = 0x0138
	wmTimer           = 0x0113
	ssNotify          = 0x0100
	colorWindow       = 5
	bkModeTransparent = 1
	gmemMoveable      = 0x0002
	cfUnicodeText     = 13

	settingsListID     = 2001
	settingsComboID    = 2002
	settingsActionID   = 2003
	settingsEnableID   = 2004
	settingsUpdateID   = 2006
	settingsRemoveID   = 2007
	settingsProbeID    = 2008
	settingsSaveID     = 2009
	settingsCancelID   = 2010
	settingsGameListID = 2013
	settingsLanguageID = 2014
	aboutJoinGroupID   = 3001
	aboutGitHubID      = 3002
	aboutCloseID       = 3003
	aboutStatusID      = 3004
	aboutStatusTimerID = 3005
	aboutCheckUpdateID = 3006
	aboutStatusTimeout = 2500
	aboutWindowWidth   = 440
	aboutWindowHeight  = 280

	modNoRepeat = 0x4000

	globalHotkeyProbeIDBase = 0x7000
	settingsAddGameID       = 2011
	settingsRemoveGameID    = 2012

	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnNoChangeDir   = 0x00000008
	ofnExplorer      = 0x00080000
)

var (
	settingsUser32           = windows.NewLazySystemDLL("user32.dll")
	settingsComdlg32         = windows.NewLazySystemDLL("comdlg32.dll")
	settingsGdi32            = windows.NewLazySystemDLL("gdi32.dll")
	procRegisterHotKey       = settingsUser32.NewProc("RegisterHotKey")
	procUnregisterHotKey     = settingsUser32.NewProc("UnregisterHotKey")
	procSetWindowTextW       = settingsUser32.NewProc("SetWindowTextW")
	procGetWindowTextW       = settingsUser32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW = settingsUser32.NewProc("GetWindowTextLengthW")
	procSendMessageW         = settingsUser32.NewProc("SendMessageW")
	procShowWindow           = settingsUser32.NewProc("ShowWindow")
	procMessageBoxW          = settingsUser32.NewProc("MessageBoxW")
	procIsDialogMessageW     = settingsUser32.NewProc("IsDialogMessageW")
	procGetAncestor          = settingsUser32.NewProc("GetAncestor")
	procGetDlgCtrlID         = settingsUser32.NewProc("GetDlgCtrlID")
	procGetSysColorBrush     = settingsUser32.NewProc("GetSysColorBrush")
	procGetSystemMetrics     = settingsUser32.NewProc("GetSystemMetrics")
	procSetTimer             = settingsUser32.NewProc("SetTimer")
	procKillTimer            = settingsUser32.NewProc("KillTimer")
	procOpenClipboard        = settingsUser32.NewProc("OpenClipboard")
	procEmptyClipboard       = settingsUser32.NewProc("EmptyClipboard")
	procSetClipboardData     = settingsUser32.NewProc("SetClipboardData")
	procCloseClipboard       = settingsUser32.NewProc("CloseClipboard")
	procSetBkMode            = settingsGdi32.NewProc("SetBkMode")
	procSetTextColor         = settingsGdi32.NewProc("SetTextColor")
	procGlobalAlloc          = kernel32.NewProc("GlobalAlloc")
	procGlobalLock           = kernel32.NewProc("GlobalLock")
	procGlobalUnlock         = kernel32.NewProc("GlobalUnlock")
	procGlobalFree           = kernel32.NewProc("GlobalFree")
	procGetOpenFileNameW     = settingsComdlg32.NewProc("GetOpenFileNameW")
	procCommDlgExtendedError = settingsComdlg32.NewProc("CommDlgExtendedError")
	settingsWndProcCallback  = windows.NewCallback(settingsWindowProc)

	settingsClassRegistered bool
	aboutClassRegistered    bool
	aboutWindowBrush        windows.Handle
	aboutWndProcCallback    = windows.NewCallback(aboutWindowProc)
	settingsActions         = []struct {
		value string
		label string
	}{
		{hotkeyActionCopy, "action_copy"},
		{hotkeyActionFind, "action_find"},
		{hotkeyActionRefresh, "action_refresh"},
		{hotkeyActionPaste, "action_paste"},
		{hotkeyActionCut, "action_cut"},
		{hotkeyActionUndo, "action_undo"},
		{hotkeyActionSave, "action_save"},
		{hotkeyActionSelectAll, "action_select_all"},
		{hotkeyActionNew, "action_new"},
		{hotkeyActionNewTab, "action_new_tab"},
		{hotkeyActionCloseTab, "action_close_tab"},
		{hotkeyActionCloseWindow, "action_close_window"},
		{hotkeyActionSwitchWindow, "action_switch_window"},
	}
)

type openFileName struct {
	StructSize       uint32
	Owner            windows.Handle
	Instance         windows.Handle
	Filter           *uint16
	CustomFilter     *uint16
	MaxCustFilter    uint32
	FilterIndex      uint32
	File             *uint16
	MaxFile          uint32
	FileTitle        *uint16
	MaxFileTitle     uint32
	InitialDir       *uint16
	Title            *uint16
	Flags            uint32
	FileOffset       uint16
	FileExtension    uint16
	DefaultExtension *uint16
	CustData         uintptr
	Hook             uintptr
	TemplateName     *uint16
	Reserved         uintptr
	Reserved2        uint32
	FlagsEx          uint32
}

func (a *app) showSettingsWindow() error {
	if a.settingsHwnd != 0 {
		procShowWindow.Call(uintptr(a.settingsHwnd), swShow)
		procSetForegroundWindow.Call(uintptr(a.settingsHwnd))
		return nil
	}
	if err := registerSettingsWindowClass(); err != nil {
		return err
	}

	a.cancelPendingAltCombo()
	a.settingsDraft = append([]hotkeyConfig(nil), a.cfg.Hotkeys...)
	a.settingsSelected = 0
	a.settingsConflicts = nil

	className, err := windows.UTF16PtrFromString("AltCmdSettingsWindow")
	if err != nil {
		return err
	}
	title, err := windows.UTF16PtrFromString(tr(a.currentLanguage(), "settings_title"))
	if err != nil {
		return err
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	hwnd, _, createErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsOverlapped|wsVisible,
		100, 100, 700, 680,
		0, 0, hInstance, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW(settings) failed: %w", createErr)
	}
	a.settingsHwnd = windows.Handle(hwnd)
	if err := a.createSettingsControls(); err != nil {
		procDestroyWindow.Call(hwnd)
		return err
	}
	a.refreshSettingsList()
	if len(a.settingsDraft) != 0 {
		a.loadSettingsSelection(0)
	}
	procSetForegroundWindow.Call(hwnd)
	return nil
}

func registerSettingsWindowClass() error {
	if settingsClassRegistered {
		return nil
	}
	className, err := windows.UTF16PtrFromString("AltCmdSettingsWindow")
	if err != nil {
		return err
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	wc := wndclassex{
		CbSize:        uint32(unsafe.Sizeof(wndclassex{})),
		LpfnWndProc:   settingsWndProcCallback,
		HInstance:     windows.Handle(hInstance),
		HIcon:         loadAppIconHandle(),
		HIconSm:       loadAppIconHandle(),
		HbrBackground: windows.Handle(6),
		LpszClassName: className,
	}
	r, _, registerErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if r == 0 {
		const errClassAlreadyExists syscall.Errno = 1410
		if !errors.Is(registerErr, errClassAlreadyExists) {
			return fmt.Errorf("RegisterClassExW(settings) failed: %w", registerErr)
		}
	}
	settingsClassRegistered = true
	return nil
}

func (a *app) createSettingsControls() error {
	var err error
	language := a.currentLanguage()
	a.settingsList, err = createSettingsControl("LISTBOX", "", wsChild|wsVisible|wsBorder|wsVScroll|wsHScroll|wsTabStop|lbsNotify|lbsHasStrings, 20, 20, 285, 365, settingsListID, 0)
	if err != nil {
		return err
	}
	if _, err = createSettingsControl("STATIC", tr(language, "settings_shortcut"), wsChild|wsVisible, 325, 25, 300, 22, 0, 0); err != nil {
		return err
	}
	a.settingsCombo, err = createSettingsControl("EDIT", "", wsChild|wsVisible|wsBorder|wsTabStop|esAutoHScroll, 325, 50, 330, 28, settingsComboID, wsExClientEdge)
	if err != nil {
		return err
	}
	if _, err = createSettingsControl("STATIC", tr(language, "settings_action"), wsChild|wsVisible, 325, 95, 300, 22, 0, 0); err != nil {
		return err
	}
	a.settingsAction, err = createSettingsControl("COMBOBOX", "", wsChild|wsVisible|wsTabStop|cbsDropDown|cbsHasStrings, 325, 120, 330, 220, settingsActionID, wsExClientEdge)
	if err != nil {
		return err
	}
	for _, action := range settingsActions {
		addSettingsString(a.settingsAction, cbAddString, tr(language, action.label))
	}
	procSendMessageW.Call(uintptr(a.settingsAction), cbSetCurSel, 0, 0)

	a.settingsEnabled, err = createSettingsControl("BUTTON", tr(language, "settings_enabled"), wsChild|wsVisible|wsTabStop|bsAutoCheck, 325, 165, 200, 28, settingsEnableID, 0)
	if err != nil {
		return err
	}
	procSendMessageW.Call(uintptr(a.settingsEnabled), bmSetCheck, bstChecked, 0)

	if _, err = createSettingsControl("STATIC", tr(language, "settings_hint"), wsChild|wsVisible, 325, 210, 330, 38, 0, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_update"), wsChild|wsVisible|wsTabStop, 325, 260, 150, 32, settingsUpdateID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_remove"), wsChild|wsVisible|wsTabStop, 325, 305, 160, 32, settingsRemoveID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_probe"), wsChild|wsVisible|wsTabStop, 495, 305, 160, 32, settingsProbeID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("STATIC", tr(language, "settings_save_hint"), wsChild|wsVisible, 325, 350, 330, 38, 0, 0); err != nil {
		return err
	}
	a.settingsGameStatus, err = createSettingsControl("STATIC", "", wsChild|wsVisible, 325, 390, 330, 22, 0, 0)
	if err != nil {
		return err
	}
	a.settingsGameList, err = createSettingsControl("LISTBOX", "", wsChild|wsVisible|wsBorder|wsVScroll|wsHScroll|wsTabStop|lbsHasStrings, 325, 415, 330, 65, settingsGameListID, 0)
	if err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_add_game"), wsChild|wsVisible|wsTabStop, 325, 485, 145, 30, settingsAddGameID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_remove_game"), wsChild|wsVisible|wsTabStop, 480, 485, 175, 30, settingsRemoveGameID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("STATIC", tr(language, "settings_language"), wsChild|wsVisible, 325, 555, 90, 22, 0, 0); err != nil {
		return err
	}
	a.settingsLanguage, err = createSettingsControl("COMBOBOX", "", wsChild|wsVisible|wsTabStop|cbsDropDown|cbsHasStrings, 420, 550, 235, 180, settingsLanguageID, wsExClientEdge)
	if err != nil {
		return err
	}
	addSettingsString(a.settingsLanguage, cbAddString, tr(language, "language_system"))
	selectedLanguage := 0
	if configured := normalizeLanguage(a.cfg.Language); configured != "" {
		for i, option := range supportedLanguages {
			addSettingsString(a.settingsLanguage, cbAddString, languageDisplayName(option.code, language))
			if option.code == configured {
				selectedLanguage = i + 1
			}
		}
	} else {
		for _, option := range supportedLanguages {
			addSettingsString(a.settingsLanguage, cbAddString, languageDisplayName(option.code, language))
		}
	}
	procSendMessageW.Call(uintptr(a.settingsLanguage), cbSetCurSel, uintptr(selectedLanguage), 0)
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_save"), wsChild|wsVisible|wsTabStop, 375, 590, 180, 34, settingsSaveID, 0); err != nil {
		return err
	}
	if _, err = createSettingsControl("BUTTON", tr(language, "settings_cancel"), wsChild|wsVisible|wsTabStop, 565, 590, 90, 34, settingsCancelID, 0); err != nil {
		return err
	}
	a.updateGameStatus()
	a.refreshGameProcessList()
	return nil
}

func createSettingsControl(className, text string, style uint32, x, y, width, height, id int, exStyle uint32) (windows.Handle, error) {
	classPtr, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, err
	}
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0, err
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	parent := uintptr(0)
	if appState != nil {
		parent = uintptr(appState.settingsHwnd)
	}
	hwnd, _, createErr := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(classPtr)),
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		parent, uintptr(id), hInstance, 0,
	)
	if hwnd == 0 {
		return 0, fmt.Errorf("create %s control failed: %w", className, createErr)
	}
	return windows.Handle(hwnd), nil
}

func settingsWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if appState == nil {
		return 0
	}
	switch message {
	case wmCommand:
		controlID := int(uint16(wParam & 0xFFFF))
		notification := uint16((wParam >> 16) & 0xFFFF)
		if controlID == settingsListID && notification == lbnSelChange {
			selected, _, _ := procSendMessageW.Call(uintptr(appState.settingsList), lbGetCurSel, 0, 0)
			index := int(int32(selected))
			appState.loadSettingsSelection(index)
			return 0
		}
		if notification == bnClicked {
			switch controlID {
			case settingsUpdateID:
				appState.updateSettingsEntry()
			case settingsRemoveID:
				appState.removeSettingsEntry()
			case settingsProbeID:
				appState.probeSettingsConflicts()
			case settingsAddGameID:
				appState.addGameExecutable()
			case settingsRemoveGameID:
				appState.removeSelectedGameProcess()
			case settingsSaveID:
				appState.saveSettings()
			case settingsCancelID:
				procDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if appState.settingsHwnd == windows.Handle(hwnd) {
			appState.settingsHwnd = 0
			appState.settingsList = 0
			appState.settingsGameList = 0
			appState.settingsCombo = 0
			appState.settingsAction = 0
			appState.settingsEnabled = 0
			appState.settingsLanguage = 0
			appState.settingsDraft = nil
			appState.settingsConflicts = nil
			appState.settingsSelected = -1
			appState.settingsGameStatus = 0
		}
		return 0
	default:
		result, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return result
	}
}

func (a *app) refreshSettingsList() {
	procSendMessageW.Call(uintptr(a.settingsList), lbResetContent, 0, 0)
	for i, item := range a.settingsDraft {
		status := tr(a.currentLanguage(), "status_enabled")
		if !item.Enabled {
			status = tr(a.currentLanguage(), "status_disabled")
		}
		action := settingsActionLabel(a.currentLanguage(), item.Action)
		conflict := ""
		if result, ok := a.settingsConflicts[i]; ok {
			conflict = "    [" + conflictStatusLabel(a.currentLanguage(), result) + "]"
		}
		addSettingsString(a.settingsList, lbAddString, fmt.Sprintf("%s    %s    [%s]%s", item.Combo, action, status, conflict))
	}
	if a.settingsSelected >= 0 && a.settingsSelected < len(a.settingsDraft) {
		procSendMessageW.Call(uintptr(a.settingsList), lbSetCurSel, uintptr(a.settingsSelected), 0)
	}
}

func (a *app) loadSettingsSelection(index int) {
	a.settingsSelected = index
	if index < 0 || index >= len(a.settingsDraft) {
		setWindowText(a.settingsCombo, "")
		procSendMessageW.Call(uintptr(a.settingsAction), cbSetCurSel, 0, 0)
		procSendMessageW.Call(uintptr(a.settingsEnabled), bmSetCheck, bstChecked, 0)
		return
	}
	item := a.settingsDraft[index]
	if err := setWindowText(a.settingsCombo, item.Combo); err != nil {
		setWindowText(a.settingsCombo, "")
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "msg_invalid_character"), true)
	}
	actionIndex := -1
	for i, action := range settingsActions {
		if action.value == item.Action {
			actionIndex = i
			break
		}
	}
	procSendMessageW.Call(uintptr(a.settingsAction), cbSetCurSel, uintptr(actionIndex), 0)
	check := uintptr(0)
	if item.Enabled {
		check = bstChecked
	}
	procSendMessageW.Call(uintptr(a.settingsEnabled), bmSetCheck, check, 0)
}

func (a *app) readSettingsEntry() (hotkeyConfig, error) {
	combo := strings.TrimSpace(getWindowText(a.settingsCombo))
	mods, _, err := parseCombo(combo)
	if err != nil {
		return hotkeyConfig{}, fmt.Errorf(tr(a.currentLanguage(), "msg_invalid_format"), err)
	}
	if mods != modAlt {
		return hotkeyConfig{}, errors.New(tr(a.currentLanguage(), "msg_only_alt"))
	}
	selected, _, _ := procSendMessageW.Call(uintptr(a.settingsAction), cbGetCurSel, 0, 0)
	actionIndex := int(int32(selected))
	if actionIndex < 0 || actionIndex >= len(settingsActions) {
		return hotkeyConfig{}, errors.New(tr(a.currentLanguage(), "msg_select_action"))
	}
	enabled, _, _ := procSendMessageW.Call(uintptr(a.settingsEnabled), bmGetCheck, 0, 0)
	return hotkeyConfig{
		Combo:   combo,
		Action:  settingsActions[actionIndex].value,
		Enabled: enabled == bstChecked,
	}, nil
}

func (a *app) updateSettingsEntry() {
	if a.settingsSelected < 0 || a.settingsSelected >= len(a.settingsDraft) {
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "msg_select_update"), true)
		return
	}
	item, err := a.readSettingsEntry()
	if err != nil {
		showSettingsMessage(a.settingsHwnd, err.Error(), true)
		return
	}
	a.settingsDraft[a.settingsSelected] = item
	a.settingsConflicts = nil
	a.refreshSettingsList()
	a.loadSettingsSelection(a.settingsSelected)
}

func (a *app) removeSettingsEntry() {
	if a.settingsSelected < 0 || a.settingsSelected >= len(a.settingsDraft) {
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "msg_select_delete"), true)
		return
	}
	a.settingsDraft = append(a.settingsDraft[:a.settingsSelected], a.settingsDraft[a.settingsSelected+1:]...)
	a.settingsConflicts = nil
	if a.settingsSelected >= len(a.settingsDraft) {
		a.settingsSelected = len(a.settingsDraft) - 1
	}
	a.refreshSettingsList()
	a.loadSettingsSelection(a.settingsSelected)
}

func (a *app) probeSettingsConflicts() {
	conflicts, messages := inspectHotkeyConflicts(a.settingsDraft, func(index int, mods, key uint) (bool, error) {
		conflict, err := probeWindowsRegisteredHotkey(a.hwnd, globalHotkeyProbeIDBase+index, mods, key)
		if err != nil {
			log.Printf("probe global hotkey %s failed: %v", a.settingsDraft[index].Combo, err)
		}
		return conflict, err
	}, a.currentLanguage())
	a.settingsConflicts = conflicts
	a.refreshSettingsList()
	if len(messages) == 0 {
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "conflict_none"), false)
		return
	}
	showSettingsMessage(
		a.settingsHwnd,
		fmt.Sprintf(tr(a.currentLanguage(), "conflict_results"), strings.Join(messages, "\n")),
		false,
	)
}

func (a *app) addGameExecutable() {
	path, selected, err := selectGameExecutable(a.settingsHwnd)
	if err != nil {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_choose_game_failed"), err), true)
		return
	}
	if !selected {
		return
	}

	cfg := a.cfg
	cfg.GameProcesses = append([]string(nil), a.cfg.GameProcesses...)
	added, processName := addGameProcess(&cfg, path)
	if !added && cfg.GameModeEnabled {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_game_duplicate"), processName), false)
		return
	}
	cfg.GameModeEnabled = true
	if err := saveConfig(a.configPath, cfg); err != nil {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_save_games_failed"), err), true)
		return
	}

	a.cfg = cfg
	a.updateGameStatus()
	a.refreshGameProcessList()
	if added {
		showSettingsMessage(
			a.settingsHwnd,
			fmt.Sprintf(tr(a.currentLanguage(), "msg_game_added"), processName),
			false,
		)
	} else {
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "msg_game_mode_enabled"), false)
	}
}

func (a *app) removeSelectedGameProcess() {
	selected, _, _ := procSendMessageW.Call(uintptr(a.settingsGameList), lbGetCurSel, 0, 0)
	index := int(int32(selected))
	cfg := a.cfg
	cfg.GameProcesses = append([]string(nil), a.cfg.GameProcesses...)
	processName, removed := removeGameProcess(&cfg, index)
	if !removed {
		showSettingsMessage(a.settingsHwnd, tr(a.currentLanguage(), "msg_select_game_delete"), true)
		return
	}
	if err := saveConfig(a.configPath, cfg); err != nil {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_save_games_failed"), err), true)
		return
	}

	a.cfg = cfg
	a.updateGameStatus()
	a.refreshGameProcessList()
	showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_game_removed"), processName), false)
}

func selectGameExecutable(owner windows.Handle) (string, bool, error) {
	language := languageEnglish
	if appState != nil {
		language = appState.currentLanguage()
	}
	filter := append(utf16.Encode([]rune(tr(language, "msg_applications_filter"))), 0)
	title, err := windows.UTF16PtrFromString(tr(language, "msg_choose_game"))
	if err != nil {
		return "", false, err
	}
	fileBuffer := make([]uint16, windows.MAX_PATH)
	ofn := openFileName{
		StructSize: uint32(unsafe.Sizeof(openFileName{})),
		Owner:      owner,
		Filter:     &filter[0],
		File:       &fileBuffer[0],
		MaxFile:    uint32(len(fileBuffer)),
		Title:      title,
		Flags:      ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir | ofnExplorer,
	}
	result, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if result == 0 {
		extendedError, _, _ := procCommDlgExtendedError.Call()
		if extendedError == 0 {
			return "", false, nil
		}
		return "", false, fmt.Errorf("common file dialog error 0x%X", extendedError)
	}
	path := windows.UTF16ToString(fileBuffer)
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return "", false, errors.New(tr(language, "msg_not_exe"))
	}
	return path, true, nil
}

func addGameProcess(cfg *config, executablePath string) (bool, string) {
	executablePath = strings.TrimSpace(executablePath)
	if !strings.EqualFold(filepath.Ext(executablePath), ".exe") {
		return false, ""
	}
	processName := strings.ToLower(filepath.Base(executablePath))
	if processName == "" || processName == "." || processName == string(filepath.Separator) {
		return false, processName
	}
	for _, existing := range cfg.GameProcesses {
		if strings.EqualFold(strings.TrimSpace(existing), processName) {
			return false, processName
		}
	}
	cfg.GameProcesses = append(cfg.GameProcesses, processName)
	cfg.GameModeEnabled = true
	return true, processName
}

func removeGameProcess(cfg *config, index int) (string, bool) {
	if index < 0 || index >= len(cfg.GameProcesses) {
		return "", false
	}
	processName := cfg.GameProcesses[index]
	cfg.GameProcesses = append(cfg.GameProcesses[:index], cfg.GameProcesses[index+1:]...)
	return processName, true
}

func (a *app) updateGameStatus() {
	if a.settingsGameStatus == 0 {
		return
	}
	if err := setWindowText(
		a.settingsGameStatus,
		fmt.Sprintf(tr(a.currentLanguage(), "settings_game_status"), len(a.cfg.GameProcesses)),
	); err != nil {
		log.Printf("update game process status failed: %v", err)
	}
}

func (a *app) refreshGameProcessList() {
	if a.settingsGameList == 0 {
		return
	}
	procSendMessageW.Call(uintptr(a.settingsGameList), lbResetContent, 0, 0)
	for _, processName := range a.cfg.GameProcesses {
		addSettingsString(a.settingsGameList, lbAddString, processName)
	}
}

func inspectHotkeyConflicts(
	hotkeys []hotkeyConfig,
	probe func(index int, mods, key uint) (bool, error),
	languages ...string,
) (map[int]string, []string) {
	language := languageSimplified
	if len(languages) > 0 {
		language = languages[0]
	}
	results := make(map[int]string)
	messages := make([]string, 0)
	seen := make(map[string]int)

	for i, item := range hotkeys {
		if !item.Enabled {
			results[i] = tr(language, "conflict_not_enabled")
			continue
		}
		mods, key, err := parseCombo(item.Combo)
		if err != nil || mods != modAlt {
			results[i] = tr(language, "conflict_invalid")
			messages = append(messages, fmt.Sprintf(tr(language, "conflict_invalid_message"), item.Combo))
			continue
		}
		signature := fmt.Sprintf("%d:%d", mods, key)
		if previous, ok := seen[signature]; ok {
			results[previous] = tr(language, "conflict_duplicate")
			results[i] = tr(language, "conflict_duplicate")
			messages = append(messages, fmt.Sprintf(tr(language, "conflict_duplicate_message"), item.Combo, previous+1))
			continue
		}
		seen[signature] = i

		conflict, err := probe(i, mods, key)
		if err != nil {
			results[i] = tr(language, "conflict_unknown")
			messages = append(messages, fmt.Sprintf(tr(language, "conflict_unknown_message"), item.Combo))
			continue
		}
		if conflict {
			results[i] = tr(language, "conflict_system")
			messages = append(messages, fmt.Sprintf(tr(language, "conflict_system_message"), item.Combo))
			continue
		}
		results[i] = tr(language, "conflict_clear")
	}
	return results, messages
}

func probeWindowsRegisteredHotkey(hwnd windows.Handle, id int, mods, key uint) (bool, error) {
	result, _, callErr := procRegisterHotKey.Call(
		uintptr(hwnd),
		uintptr(id),
		uintptr(mods|modNoRepeat),
		uintptr(key),
	)
	if result == 0 {
		if isHotkeyAlreadyRegistered(callErr) {
			return true, nil
		}
		return false, fmt.Errorf("RegisterHotKey failed: %w", callErr)
	}

	result, _, unregisterErr := procUnregisterHotKey.Call(uintptr(hwnd), uintptr(id))
	if result == 0 {
		return false, fmt.Errorf("UnregisterHotKey failed: %w", unregisterErr)
	}
	return false, nil
}

func isHotkeyAlreadyRegistered(err error) bool {
	return errors.Is(err, windows.ERROR_HOTKEY_ALREADY_REGISTERED)
}

func (a *app) saveSettings() {
	if a.settingsSelected >= 0 && a.settingsSelected < len(a.settingsDraft) {
		item, err := a.readSettingsEntry()
		if err != nil {
			showSettingsMessage(a.settingsHwnd, err.Error(), true)
			return
		}
		a.settingsDraft[a.settingsSelected] = item
	}

	seen := make(map[string]struct{}, len(a.settingsDraft))
	for i, item := range a.settingsDraft {
		if !isSupportedAction(item.Action) {
			showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_invalid_action_item"), i+1), true)
			return
		}
		mods, key, err := parseCombo(item.Combo)
		if err != nil || mods != modAlt {
			showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_invalid_shortcut_item"), i+1), true)
			return
		}
		signature := fmt.Sprintf("%d:%d", mods, key)
		if _, exists := seen[signature]; exists {
			showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_duplicate_shortcut_item"), i+1), true)
			return
		}
		seen[signature] = struct{}{}
	}

	cfg := a.cfg
	cfg.Hotkeys = append([]hotkeyConfig(nil), a.settingsDraft...)
	languageSelection, _, _ := procSendMessageW.Call(uintptr(a.settingsLanguage), cbGetCurSel, 0, 0)
	selectedLanguage := int(int32(languageSelection))
	cfg.Language = ""
	if selectedLanguage > 0 && selectedLanguage <= len(supportedLanguages) {
		cfg.Language = supportedLanguages[selectedLanguage-1].code
	}
	if err := saveConfig(a.configPath, cfg); err != nil {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_save_config_failed"), err), true)
		return
	}
	a.cfg = cfg
	a.language = configuredOrSystemLanguage(cfg.Language)
	a.registerHotkeys()
	if err := applyAutoStart(a.cfg.AutoStart); err != nil {
		showSettingsMessage(a.settingsHwnd, fmt.Sprintf(tr(a.currentLanguage(), "msg_settings_saved_startup_failed"), err), false)
	}
	procDestroyWindow.Call(uintptr(a.settingsHwnd))
}

func settingsActionLabel(language, value string) string {
	for _, action := range settingsActions {
		if action.value == value {
			return tr(language, action.label)
		}
	}
	return value
}

func conflictStatusLabel(language, status string) string {
	for _, key := range []string{
		"conflict_not_enabled", "conflict_invalid", "conflict_duplicate",
		"conflict_unknown", "conflict_system", "conflict_clear",
	} {
		if status == tr(languageSimplified, key) {
			return tr(language, key)
		}
	}
	return status
}

func addSettingsString(hwnd windows.Handle, message uintptr, text string) {
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return
	}
	procSendMessageW.Call(uintptr(hwnd), message, 0, uintptr(unsafe.Pointer(textPtr)))
}

func setWindowText(hwnd windows.Handle, text string) error {
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return err
	}
	procSetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(textPtr)))
	return nil
}

func getWindowText(hwnd windows.Handle) string {
	length, _, _ := procGetWindowTextLengthW.Call(uintptr(hwnd))
	buffer := make([]uint16, int(length)+1)
	if len(buffer) == 1 {
		return ""
	}
	procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return windows.UTF16ToString(buffer)
}

func showSettingsMessage(hwnd windows.Handle, text string, isError bool) {
	message, messageErr := windows.UTF16PtrFromString(text)
	titleText := "AltCmd Settings"
	if appState != nil {
		titleText = tr(appState.currentLanguage(), "settings_title")
	}
	title, titleErr := windows.UTF16PtrFromString(titleText)
	if messageErr != nil || titleErr != nil {
		return
	}
	icon := uintptr(mbIconInformation)
	if isError {
		icon = mbIconError
	}
	procMessageBoxW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), mbOK|icon)
}

func showUpdateMessage(hwnd windows.Handle, text string, isError bool) {
	message, messageErr := windows.UTF16PtrFromString(text)
	language := languageEnglish
	if appState != nil {
		language = appState.currentLanguage()
	}
	title, titleErr := windows.UTF16PtrFromString(tr(language, "menu_update"))
	if messageErr != nil || titleErr != nil {
		return
	}
	icon := uintptr(mbIconInformation)
	if isError {
		icon = mbIconError
	}
	procMessageBoxW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), mbOK|icon)
}

func showUpdateDownloadPrompt(hwnd windows.Handle, latestVersion string) (skipVersion bool) {
	language := languageEnglish
	if appState != nil {
		language = appState.currentLanguage()
	}
	text := fmt.Sprintf(
		tr(language, "msg_new_version"),
		latestVersion,
		applicationVersion,
	)
	message, messageErr := windows.UTF16PtrFromString(text)
	title, titleErr := windows.UTF16PtrFromString(tr(language, "menu_update"))
	if messageErr != nil || titleErr != nil {
		return false
	}
	choice, _, _ := procMessageBoxW.Call(
		uintptr(hwnd),
		uintptr(unsafe.Pointer(message)),
		uintptr(unsafe.Pointer(title)),
		mbYesNo|mbIconInformation,
	)
	switch choice {
	case idYes:
		if err := openURL(uintptr(hwnd), releaseDownloadURL); err != nil {
			showUpdateMessage(hwnd, fmt.Sprintf(tr(language, "msg_open_download_failed"), err), true)
		}
	case idNo:
		return true
	}
	return false
}

func showAboutDialog(hwnd windows.Handle) error {
	if appState == nil {
		return errors.New("application is not initialized")
	}
	if appState.aboutHwnd != 0 {
		procShowWindow.Call(uintptr(appState.aboutHwnd), swShow)
		procSetForegroundWindow.Call(uintptr(appState.aboutHwnd))
		return nil
	}
	if err := registerAboutWindowClass(); err != nil {
		return err
	}

	className, err := windows.UTF16PtrFromString("AltCmdAboutWindow")
	if err != nil {
		return fmt.Errorf("format about window class failed: %w", err)
	}
	title, err := windows.UTF16PtrFromString(tr(appState.currentLanguage(), "about_title"))
	if err != nil {
		return fmt.Errorf("format about window title failed: %w", err)
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	screenWidth, _, _ := procGetSystemMetrics.Call(0)
	screenHeight, _, _ := procGetSystemMetrics.Call(1)
	windowX := (int(screenWidth) - aboutWindowWidth) / 2
	windowY := (int(screenHeight) - aboutWindowHeight) / 2
	window, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(title)),
		wsCaption|wsSysMenu|wsVisible,
		uintptr(windowX), uintptr(windowY), aboutWindowWidth, aboutWindowHeight,
		uintptr(hwnd), 0, hInstance, 0,
	)
	if window == 0 {
		return fmt.Errorf("CreateWindowExW(about) failed: %w", callErr)
	}
	appState.aboutHwnd = windows.Handle(window)
	if err := createAboutControls(appState.aboutHwnd); err != nil {
		procDestroyWindow.Call(window)
		return err
	}
	procSetForegroundWindow.Call(window)
	return nil
}

func registerAboutWindowClass() error {
	if aboutClassRegistered {
		return nil
	}
	className, err := windows.UTF16PtrFromString("AltCmdAboutWindow")
	if err != nil {
		return fmt.Errorf("format about window class failed: %w", err)
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	brush, _, _ := procGetSysColorBrush.Call(colorWindow)
	if brush == 0 {
		return errors.New("GetSysColorBrush(COLOR_WINDOW) failed")
	}
	aboutWindowBrush = windows.Handle(brush)
	wc := wndclassex{
		CbSize:        uint32(unsafe.Sizeof(wndclassex{})),
		LpfnWndProc:   aboutWndProcCallback,
		HInstance:     windows.Handle(hInstance),
		HIcon:         loadAppIconHandle(),
		HIconSm:       loadAppIconHandle(),
		HbrBackground: aboutWindowBrush,
		LpszClassName: className,
	}
	result, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	if result == 0 {
		const errClassAlreadyExists syscall.Errno = 1410
		if !errors.Is(callErr, errClassAlreadyExists) {
			return fmt.Errorf("RegisterClassExW(about) failed: %w", callErr)
		}
	}
	aboutClassRegistered = true
	return nil
}

func createAboutControls(parent windows.Handle) error {
	language := languageEnglish
	if appState != nil {
		language = appState.currentLanguage()
	}
	if _, err := createAboutControl(parent, "STATIC", fmt.Sprintf("AltCmd %s", applicationVersion), wsChild|wsVisible, 24, 24, 380, 30, 0); err != nil {
		return err
	}
	if _, err := createAboutControl(parent, "STATIC", tr(language, "about_description"), wsChild|wsVisible, 24, 62, 380, 24, 0); err != nil {
		return err
	}
	if _, err := createAboutControl(parent, "STATIC", tr(language, "about_group"), wsChild|wsVisible|wsTabStop|ssNotify, 24, 110, 340, 26, aboutJoinGroupID); err != nil {
		return err
	}
	if _, err := createAboutControl(parent, "STATIC", "github.com/lylyong/AltCmd", wsChild|wsVisible|wsTabStop|ssNotify, 24, 150, 340, 26, aboutGitHubID); err != nil {
		return err
	}
	status, err := createAboutControl(parent, "STATIC", "", wsChild|wsVisible, 24, 190, 180, 30, aboutStatusID)
	if err != nil {
		return err
	}
	if appState != nil {
		appState.aboutStatus = status
	}
	if _, err := createAboutControl(parent, "BUTTON", tr(language, "about_check_update"), wsChild|wsVisible|wsTabStop, 205, 190, 120, 30, aboutCheckUpdateID); err != nil {
		return err
	}
	if _, err := createAboutControl(parent, "BUTTON", tr(language, "about_close"), wsChild|wsVisible|wsTabStop, 335, 190, 75, 30, aboutCloseID); err != nil {
		return err
	}
	return nil
}

func createAboutControl(parent windows.Handle, className, text string, style uint32, x, y, width, height, id int) (windows.Handle, error) {
	classPtr, err := windows.UTF16PtrFromString(className)
	if err != nil {
		return 0, fmt.Errorf("format about control class failed: %w", err)
	}
	textPtr, err := windows.UTF16PtrFromString(text)
	if err != nil {
		return 0, fmt.Errorf("format about control text failed: %w", err)
	}
	hInstance, _, _ := procGetModuleHandleW.Call(0)
	control, _, callErr := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(classPtr)),
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		uintptr(parent), uintptr(id), hInstance, 0,
	)
	if control == 0 {
		return 0, fmt.Errorf("create about %s control failed: %w", className, callErr)
	}
	return windows.Handle(control), nil
}

func aboutWindowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if appState == nil {
		return 0
	}
	switch message {
	case wmCtlColorStatic:
		controlID, _, _ := procGetDlgCtrlID.Call(lParam)
		textColor := uintptr(0x0028201A)
		if controlID == aboutJoinGroupID || controlID == aboutGitHubID {
			textColor = 0x00D76B1F
		}
		procSetTextColor.Call(wParam, textColor)
		procSetBkMode.Call(wParam, bkModeTransparent)
		return uintptr(aboutWindowBrush)
	case wmTimer:
		if wParam == aboutStatusTimerID {
			procKillTimer.Call(hwnd, aboutStatusTimerID)
			setWindowText(windows.Handle(appState.aboutStatus), "")
		}
		return 0
	case wmCommand:
		controlID := int(uint16(wParam & 0xFFFF))
		notification := uint16((wParam >> 16) & 0xFFFF)
		if notification == bnClicked {
			switch controlID {
			case aboutJoinGroupID:
				if err := copyTextToClipboard(hwnd, "1102396065"); err != nil {
					setAboutStatus(fmt.Sprintf(tr(appState.currentLanguage(), "msg_clipboard_failed"), err))
				} else {
					setAboutStatus(tr(appState.currentLanguage(), "msg_group_copied"))
				}
			case aboutGitHubID:
				if err := openURL(hwnd, projectURL); err != nil {
					showSettingsMessage(windows.Handle(hwnd), fmt.Sprintf(tr(appState.currentLanguage(), "msg_open_github_failed"), err), true)
				}
			case aboutCheckUpdateID:
				appState.startUpdateCheck(true)
			case aboutCloseID:
				procDestroyWindow.Call(hwnd)
			}
		}
		return 0
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		if appState.aboutHwnd == windows.Handle(hwnd) {
			appState.aboutHwnd = 0
			appState.aboutStatus = 0
		}
		return 0
	default:
		result, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
		return result
	}
}

func setAboutStatus(text string) {
	if appState == nil || appState.aboutStatus == 0 {
		return
	}
	if err := setWindowText(appState.aboutStatus, text); err != nil {
		log.Printf("update about status failed: %v", err)
		return
	}
	procKillTimer.Call(uintptr(appState.aboutHwnd), aboutStatusTimerID)
	timer, _, timerErr := procSetTimer.Call(uintptr(appState.aboutHwnd), aboutStatusTimerID, aboutStatusTimeout, 0)
	if timer == 0 {
		log.Printf("start about status timer failed: %v", timerErr)
	}
}

func copyTextToClipboard(hwnd uintptr, text string) (resultErr error) {
	opened, _, openErr := procOpenClipboard.Call(hwnd)
	if opened == 0 {
		return fmt.Errorf("OpenClipboard failed: %w", openErr)
	}
	defer func() {
		closed, _, closeErr := procCloseClipboard.Call()
		if closed == 0 && resultErr == nil {
			resultErr = fmt.Errorf("CloseClipboard failed: %w", closeErr)
		}
	}()

	empty, _, emptyErr := procEmptyClipboard.Call()
	if empty == 0 {
		return fmt.Errorf("EmptyClipboard failed: %w", emptyErr)
	}
	units := append(utf16.Encode([]rune(text)), 0)
	size := uintptr(len(units)) * unsafe.Sizeof(uint16(0))
	memory, _, allocErr := procGlobalAlloc.Call(gmemMoveable, size)
	if memory == 0 {
		return fmt.Errorf("GlobalAlloc failed: %w", allocErr)
	}
	clipboardMemory := windows.Handle(memory)
	locked, _, lockErr := procGlobalLock.Call(memory)
	if locked == 0 {
		procGlobalFree.Call(memory)
		return fmt.Errorf("GlobalLock failed: %w", lockErr)
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(locked)), len(units)), units)
	procGlobalUnlock.Call(memory)

	set, _, setErr := procSetClipboardData.Call(cfUnicodeText, memory)
	if set == 0 {
		procGlobalFree.Call(uintptr(clipboardMemory))
		return fmt.Errorf("SetClipboardData failed: %w", setErr)
	}
	return nil
}

func openURL(hwnd uintptr, url string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return fmt.Errorf("format shell operation failed: %w", err)
	}
	link, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return fmt.Errorf("format URL failed: %w", err)
	}
	result, _, _ := procShellExecuteW.Call(
		hwnd,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(link)),
		0, 0, swShow,
	)
	if result <= 32 {
		return fmt.Errorf("Windows could not open URL (ShellExecuteW result %d)", result)
	}
	return nil
}
