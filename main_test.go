package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestNextSwitchableWindowCyclesDespiteZOrderChanges(t *testing.T) {
	tests := []struct {
		current windows.Handle
		zOrder  []windows.Handle
		want    windows.Handle
	}{
		{current: 10, zOrder: []windows.Handle{30, 10, 40, 20}, want: 20},
		{current: 20, zOrder: []windows.Handle{20, 40, 10, 30}, want: 30},
		{current: 30, zOrder: []windows.Handle{40, 30, 20, 10}, want: 40},
		{current: 40, zOrder: []windows.Handle{40, 10, 30, 20}, want: 10},
	}

	for _, tt := range tests {
		if got := nextSwitchableWindow(tt.zOrder, tt.current); got != tt.want {
			t.Errorf("nextSwitchableWindow(%v, %d) = %d, want %d", tt.zOrder, tt.current, got, tt.want)
		}
	}
}

func TestConfigDefaultsAutoStartOnAndConsoleOff(t *testing.T) {
	var cfg config
	if err := json.Unmarshal([]byte(`{"auto_start":false}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.ShowConsole {
		t.Fatal("show_console should default to false when omitted")
	}
	if cfg.AutoStart {
		t.Fatal("an explicit auto_start=false should be respected")
	}
}

func TestConfigAutoStartDefaultsToTrue(t *testing.T) {
	var cfg config
	if err := json.Unmarshal([]byte(`{}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if !cfg.AutoStart {
		t.Fatal("auto_start should default to true when omitted")
	}
}

func TestConfigShowConsoleCanBeEnabled(t *testing.T) {
	var cfg config
	if err := json.Unmarshal([]byte(`{"show_console":true}`), &cfg); err != nil {
		t.Fatal(err)
	}
	if !cfg.ShowConsole {
		t.Fatal("show_console should respect an explicit true value")
	}
}

func TestConfigLanguageIsPersisted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := saveConfig(path, config{Language: languageJapanese}); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved config
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Language != languageJapanese {
		t.Fatalf("saved language = %q, want %q", saved.Language, languageJapanese)
	}
}

func TestDefaultConfigFollowsSystemLanguage(t *testing.T) {
	if language := defaultConfig().Language; language != "" {
		t.Fatalf("default language = %q, want empty system-default setting", language)
	}
}

func TestNormalizeLanguage(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "en-GB", want: languageEnglish},
		{input: "zh_CN", want: languageSimplified},
		{input: "zh-Hant-HK", want: languageTraditional},
		{input: "ja-JP", want: languageJapanese},
		{input: "fr-CA", want: languageFrench},
		{input: "de-AT", want: languageGerman},
		{input: "es-ES", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizeLanguage(tt.input); got != tt.want {
				t.Fatalf("normalizeLanguage(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestLanguageFromWindowsLangID(t *testing.T) {
	tests := []struct {
		langID uint16
		want   string
	}{
		{langID: 0x0404, want: languageTraditional},
		{langID: 0x0C04, want: languageTraditional},
		{langID: 0x0804, want: languageSimplified},
		{langID: 0x0409, want: languageEnglish},
		{langID: 0x0411, want: languageJapanese},
		{langID: 0x040c, want: languageFrench},
		{langID: 0x0407, want: languageGerman},
		{langID: 0x0410, want: languageEnglish},
	}
	for _, tt := range tests {
		if got := languageFromWindowsLangID(tt.langID); got != tt.want {
			t.Errorf("languageFromWindowsLangID(%#04x) = %q, want %q", tt.langID, got, tt.want)
		}
	}
}

func TestTraySettingsTranslationAvailableInAllLanguages(t *testing.T) {
	for _, option := range supportedLanguages {
		if got := tr(option.code, "menu_settings"); got == "" || got == "menu_settings" {
			t.Errorf("menu settings translation missing for %q", option.code)
		}
	}
}

func TestHomepageMenuTranslationsAvailableInAllLanguages(t *testing.T) {
	for _, option := range supportedLanguages {
		project := tr(option.code, "menu_project_homepage")
		author := tr(option.code, "menu_author_homepage")
		if project == "" || project == "menu_project_homepage" {
			t.Errorf("project homepage translation missing for %q", option.code)
		}
		if author == "" || author == "menu_author_homepage" {
			t.Errorf("author homepage translation missing for %q", option.code)
		}
		if project == author {
			t.Errorf("homepage labels are identical for %q", option.code)
		}
	}
}

func TestTranslationsAreComplete(t *testing.T) {
	for key, values := range translations {
		for i, value := range values {
			if value == "" {
				t.Errorf("translation %q is empty for language index %d", key, i)
			}
		}
	}
}

func TestApplicationVersionMatchesVersionFile(t *testing.T) {
	raw, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := applicationVersion, strings.TrimSpace(string(raw)); got != want {
		t.Fatalf("application version = %q, want VERSION value %q", got, want)
	}
}

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    bool
		wantErr bool
	}{
		{name: "new patch", current: "1.3.0", latest: "v1.3.1", want: true},
		{name: "new minor", current: "1.3.9", latest: "1.4.0", want: true},
		{name: "new major", current: "1.9.9", latest: "2.0.0", want: true},
		{name: "numeric comparison", current: "1.9.9", latest: "1.10.0", want: true},
		{name: "same version", current: "1.3.0", latest: "v1.3.0", want: false},
		{name: "release name prefix", current: "1.3.0", latest: "AltCmd1.3.1", want: true},
		{name: "same version with release name prefix", current: "1.3.0", latest: "AltCmd1.3.0", want: false},
		{name: "release name dash and v prefixes", current: "1.3.0", latest: "AltCmd-v1.3.1", want: true},
		{name: "older patch", current: "1.3.1", latest: "1.3.0", want: false},
		{name: "older major", current: "2.0.0", latest: "1.9.9", want: false},
		{name: "incomplete latest", current: "1.3.0", latest: "1.4", wantErr: true},
		{name: "prerelease latest", current: "1.3.0", latest: "1.4.0-beta", wantErr: true},
		{name: "invalid current", current: "dev", latest: "1.4.0", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := isNewerVersion(tt.current, tt.latest)
			if (err != nil) != tt.wantErr {
				t.Fatalf("isNewerVersion(%q, %q) error = %v, wantErr %v", tt.current, tt.latest, err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("isNewerVersion(%q, %q) = %v, want %v", tt.current, tt.latest, got, tt.want)
			}
		})
	}
}

func TestIsSameVersion(t *testing.T) {
	tests := []struct {
		name   string
		first  string
		second string
		want   bool
	}{
		{name: "same normalized version", first: "AltCmd1.4.0", second: "v1.4.0", want: true},
		{name: "different versions", first: "1.4.0", second: "1.4.1", want: false},
		{name: "empty versions", first: "", second: "", want: false},
		{name: "invalid versions", first: "dev", second: "dev", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSameVersion(tt.first, tt.second); got != tt.want {
				t.Fatalf("isSameVersion(%q, %q) = %v, want %v", tt.first, tt.second, got, tt.want)
			}
		})
	}
}

func TestQueryLatestRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.Header.Get("Accept"), "application/vnd.github+json"; got != want {
			t.Errorf("Accept header = %q, want %q", got, want)
		}
		if got, want := r.Header.Get("User-Agent"), "AltCmd/1.3.0"; got != want {
			t.Errorf("User-Agent header = %q, want %q", got, want)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"AltCmd1.4.0","html_url":"https://github.com/lylyong/AltCmd/releases/tag/AltCmd1.4.0"}`))
	}))
	defer server.Close()

	latest, available, err := queryLatestRelease(server.Client(), server.URL, "1.3.0")
	if err != nil {
		t.Fatal(err)
	}
	if latest != "1.4.0" || !available {
		t.Fatalf("queryLatestRelease() = (%q, %v), want (%q, true)", latest, available, "1.4.0")
	}
}

func TestQueryLatestReleaseRejectsHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	if _, _, err := queryLatestRelease(server.Client(), server.URL, "1.3.0"); err == nil {
		t.Fatal("queryLatestRelease() should reject a non-success HTTP status")
	}
}

func TestSaveConfigPersistsHotkeyEnabledState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := config{
		Hotkeys: []hotkeyConfig{
			{Combo: "Alt+C", Action: hotkeyActionCopy, Enabled: true},
			{Combo: "Alt+V", Action: hotkeyActionPaste, Enabled: false},
		},
	}
	if err := saveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved config
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Hotkeys) != 2 || !saved.Hotkeys[0].Enabled || saved.Hotkeys[1].Enabled {
		t.Fatalf("saved hotkey enabled states = %#v, want [true false]", saved.Hotkeys)
	}
}

func TestSaveConfigPersistsSkippedVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := saveConfig(path, config{SkippedVersion: "1.4.0"}); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved config
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if saved.SkippedVersion != "1.4.0" {
		t.Fatalf("saved skipped version = %q, want %q", saved.SkippedVersion, "1.4.0")
	}
}

func TestDefaultConfigEnablesAutoStartAndHidesConsole(t *testing.T) {
	cfg := defaultConfig()
	if !cfg.AutoStart {
		t.Fatal("new installations should enable auto-start")
	}
	if cfg.ShowConsole {
		t.Fatal("new installations should hide the trace console")
	}
}

func TestDefaultConfigIncludesFindHotkey(t *testing.T) {
	cfg := defaultConfig()
	found := false
	for _, item := range cfg.Hotkeys {
		if item.Combo == "Alt+F" && item.Action == hotkeyActionFind && item.Enabled {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("default config should enable Alt+F to find")
	}

	a := &app{cfg: cfg}
	a.registerHotkeys()
	id := a.altComboTable['F']
	if id == 0 || a.registeredByID[id].ActionName != hotkeyActionFind {
		t.Fatalf("Alt+F registration = %#v, want find action", a.registeredByID[id])
	}
}

func TestDefaultConfigIncludesRefreshHotkey(t *testing.T) {
	cfg := defaultConfig()
	found := false
	for _, item := range cfg.Hotkeys {
		if item.Combo == "Alt+R" && item.Action == hotkeyActionRefresh && item.Enabled {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("default config should enable Alt+R to refresh")
	}

	a := &app{cfg: cfg}
	a.registerHotkeys()
	id := a.altComboTable['R']
	if id == 0 || a.registeredByID[id].ActionName != hotkeyActionRefresh {
		t.Fatalf("Alt+R registration = %#v, want refresh action", a.registeredByID[id])
	}
}

func TestDefaultConfigIncludesNewHotkey(t *testing.T) {
	cfg := defaultConfig()
	found := false
	for _, item := range cfg.Hotkeys {
		if item.Combo == "Alt+N" && item.Action == hotkeyActionNew && item.Enabled {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("default config should enable Alt+N to send Ctrl+N")
	}

	a := &app{cfg: cfg}
	a.registerHotkeys()
	id := a.altComboTable['N']
	if id == 0 || a.registeredByID[id].ActionName != hotkeyActionNew {
		t.Fatalf("Alt+N registration = %#v, want new action", a.registeredByID[id])
	}
}

func TestMigrateConfigAddsFindHotkeyOnce(t *testing.T) {
	cfg := config{
		Hotkeys: []hotkeyConfig{
			{Combo: "Alt+C", Action: hotkeyActionCopy, Enabled: true},
		},
	}

	if !migrateConfig(&cfg) {
		t.Fatal("legacy config should be migrated")
	}
	if cfg.ConfigVersion != currentConfigVersion {
		t.Fatalf("config version = %d, want %d", cfg.ConfigVersion, currentConfigVersion)
	}
	if len(cfg.Hotkeys) != 4 ||
		cfg.Hotkeys[1] != (hotkeyConfig{Combo: "Alt+F", Action: hotkeyActionFind, Enabled: true}) ||
		cfg.Hotkeys[2] != (hotkeyConfig{Combo: "Alt+R", Action: hotkeyActionRefresh, Enabled: true}) ||
		cfg.Hotkeys[3] != (hotkeyConfig{Combo: "Alt+N", Action: hotkeyActionNew, Enabled: true}) {
		t.Fatalf("migrated hotkeys = %#v, want existing hotkey and enabled Alt+F/Alt+R/Alt+N", cfg.Hotkeys)
	}
	if migrateConfig(&cfg) {
		t.Fatal("an already migrated config should not be migrated again")
	}
}

func TestMigrateConfigVersionOneAddsRefreshHotkey(t *testing.T) {
	cfg := config{
		ConfigVersion: 1,
		Hotkeys: []hotkeyConfig{
			{Combo: "Alt+F", Action: hotkeyActionFind, Enabled: true},
		},
	}

	if !migrateConfig(&cfg) {
		t.Fatal("version-one config should be migrated")
	}
	if cfg.ConfigVersion != currentConfigVersion || len(cfg.Hotkeys) != 3 ||
		cfg.Hotkeys[1] != (hotkeyConfig{Combo: "Alt+R", Action: hotkeyActionRefresh, Enabled: true}) {
		t.Fatalf("migrated config = %#v, want enabled Alt+R refresh and Alt+N new shortcuts", cfg)
	}
	if cfg.Hotkeys[2] != (hotkeyConfig{Combo: "Alt+N", Action: hotkeyActionNew, Enabled: true}) {
		t.Fatalf("migrated Alt+N = %#v, want enabled new shortcut", cfg.Hotkeys[2])
	}
}

func TestMigrateConfigPreservesExistingAltFHotkey(t *testing.T) {
	existing := hotkeyConfig{Combo: "alt+f", Action: hotkeyActionCopy, Enabled: false}
	cfg := config{Hotkeys: []hotkeyConfig{existing}}

	if !migrateConfig(&cfg) {
		t.Fatal("legacy config version should be updated")
	}
	if len(cfg.Hotkeys) != 3 || cfg.Hotkeys[0] != existing ||
		cfg.Hotkeys[1] != (hotkeyConfig{Combo: "Alt+R", Action: hotkeyActionRefresh, Enabled: true}) ||
		cfg.Hotkeys[2] != (hotkeyConfig{Combo: "Alt+N", Action: hotkeyActionNew, Enabled: true}) {
		t.Fatalf("migration changed existing Alt+F mapping: %#v", cfg.Hotkeys)
	}
}

func TestMigrateConfigPreservesExistingAltRHotkey(t *testing.T) {
	existing := hotkeyConfig{Combo: "alt+r", Action: hotkeyActionCopy, Enabled: false}
	cfg := config{ConfigVersion: 1, Hotkeys: []hotkeyConfig{existing}}

	if !migrateConfig(&cfg) {
		t.Fatal("version-one config should be migrated")
	}
	if len(cfg.Hotkeys) != 2 || cfg.Hotkeys[0] != existing ||
		cfg.Hotkeys[1] != (hotkeyConfig{Combo: "Alt+N", Action: hotkeyActionNew, Enabled: true}) {
		t.Fatalf("migration changed existing Alt+R mapping: %#v", cfg.Hotkeys)
	}
}

func TestMigrateConfigPreservesExistingAltNHotkey(t *testing.T) {
	existing := hotkeyConfig{Combo: "alt+n", Action: hotkeyActionCopy, Enabled: false}
	cfg := config{ConfigVersion: 2, Hotkeys: []hotkeyConfig{existing}}

	if !migrateConfig(&cfg) {
		t.Fatal("version-two config should be migrated")
	}
	if len(cfg.Hotkeys) != 1 || cfg.Hotkeys[0] != existing {
		t.Fatalf("migration changed existing Alt+N mapping: %#v", cfg.Hotkeys)
	}
}

func TestInstalledExecutablePath(t *testing.T) {
	t.Setenv("LOCALAPPDATA", `C:\Users\test\AppData\Local`)
	got, err := installedExecutablePath()
	if err != nil {
		t.Fatal(err)
	}
	want := `C:\Users\test\AppData\Local\Programs\AltCmd\AltCmd.exe`
	if got != want {
		t.Fatalf("installedExecutablePath() = %q, want %q", got, want)
	}
}

func TestCopyExecutableReplacesTarget(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.exe")
	target := filepath.Join(dir, "install", "AltCmd.exe")
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("new executable"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old executable"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := copyExecutable(source, target); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("new executable")) {
		t.Fatalf("installed executable = %q, want %q", got, "new executable")
	}
}

func TestRegisterHotkeysOnlyRegistersEnabledEntries(t *testing.T) {
	a := &app{
		cfg: config{
			Hotkeys: []hotkeyConfig{
				{Combo: "Alt+C", Action: hotkeyActionCopy, Enabled: false},
				{Combo: "Alt+V", Action: hotkeyActionPaste, Enabled: true},
			},
		},
	}

	a.registerHotkeys()
	if len(a.registeredByID) != 1 || a.altComboTable['C'] != 0 || a.altComboTable['V'] == 0 {
		t.Fatalf("registered hotkeys = %#v, Alt+C=%d, Alt+V=%d; want only Alt+V", a.registeredByID, a.altComboTable['C'], a.altComboTable['V'])
	}

	a.cfg.Hotkeys[0].Enabled = true
	a.cfg.Hotkeys[1].Enabled = false
	a.registerHotkeys()
	if len(a.registeredByID) != 1 || a.altComboTable['C'] == 0 || a.altComboTable['V'] != 0 {
		t.Fatalf("after toggling, registered hotkeys = %#v, Alt+C=%d, Alt+V=%d; want only Alt+C", a.registeredByID, a.altComboTable['C'], a.altComboTable['V'])
	}
}

func TestIsTraceConsoleInvocation(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{name: "trace console", args: []string{"AltCmd.exe", traceConsoleArg, "AltCmd.log"}, want: true},
		{name: "normal startup", args: []string{"AltCmd.exe"}, want: false},
		{name: "missing log path", args: []string{"AltCmd.exe", traceConsoleArg}, want: false},
		{name: "other mode", args: []string{"AltCmd.exe", "--other", "AltCmd.log"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isTraceConsoleInvocation(tt.args); got != tt.want {
				t.Fatalf("isTraceConsoleInvocation(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestAltKeyDownCapturesMappedKeyImmediately(t *testing.T) {
	a := &app{
		altDownPending: true,
		altDownVK:      vkLMenu,
	}
	a.altComboTable['Z'] = 7

	if !a.handleHookKeyDown('Z') {
		t.Fatal("Alt+Z key-down should be swallowed")
	}
	if a.pendingByKey['Z'] != 7 {
		t.Fatalf("pending key ID = %d, want 7", a.pendingByKey['Z'])
	}
}

func TestMappedKeyRepeatIsSwallowedUntilKeyUp(t *testing.T) {
	a := &app{
		altDownPending: true,
	}
	a.altComboTable['Z'] = 9

	if !a.handleHookKeyDown('Z') || !a.handleHookKeyDown('Z') {
		t.Fatal("mapped key and its repeats should be swallowed")
	}
	if !a.handleHookKeyUp('Z') {
		t.Fatal("mapped key-up should be swallowed")
	}
	if a.pendingByKey['Z'] != 0 {
		t.Fatal("mapped key should no longer be pending after key-up")
	}
}

func TestAltComboIsNotDroppedAfterLongAltHold(t *testing.T) {
	a := &app{
		altDownPending: true,
		altDownVK:      vkLMenu,
	}
	a.altComboTable['Z'] = 11

	if !a.handleHookKeyDown('Z') {
		t.Fatal("Alt+Z should remain captured while Alt is still held")
	}
	if a.pendingByKey['Z'] != 11 {
		t.Fatalf("pending key ID = %d, want 11", a.pendingByKey['Z'])
	}
}

func TestNewAltPressClearsAbandonedChord(t *testing.T) {
	a := &app{
		pendingByKey: [256]int{'Z': 9},
	}

	if !a.handleHookKeyDown(vkLMenu) {
		t.Fatal("Alt key-down should be swallowed")
	}
	if a.pendingByKey['Z'] != 0 {
		t.Fatal("a new Alt press should not inherit an abandoned chord")
	}
}

func TestStandaloneAltPressReplaysAltTapOnKeyUp(t *testing.T) {
	var sent []input
	a := &app{
		altDownPending: true,
		altDownVK:      vkLMenu,
		sendImmediate: func(seq ...input) bool {
			sent = append(sent, seq...)
			return true
		},
	}

	if !a.handleHookKeyUp(vkLMenu) {
		t.Fatal("standalone Alt key-up should be swallowed after replay")
	}
	if len(sent) != 2 {
		t.Fatalf("sent %d input events, want Alt key-down and key-up", len(sent))
	}
	if sent[0].Ki.WVK != uint16(vkLMenu) || sent[0].Ki.DwFlags != 0 {
		t.Fatalf("first input = %#v, want left Alt key-down", sent[0])
	}
	if sent[1].Ki.WVK != uint16(vkLMenu) || sent[1].Ki.DwFlags != keyeventfKeyup {
		t.Fatalf("second input = %#v, want left Alt key-up", sent[1])
	}
	if a.altDownPending || a.altDownVK != 0 {
		t.Fatal("Alt state should be cleared after key-up")
	}
}

func TestAltKeyUpDoesNotLeakMappedKeyRelease(t *testing.T) {
	a := &app{
		altDownPending:  true,
		pendingByKey:    [256]int{'Z': 9},
		altComboHandled: true,
		sendImmediate: func(...input) bool {
			t.Fatal("a handled Alt combo must not replay Alt")
			return false
		},
	}

	if !a.handleHookKeyUp(vkLMenu) {
		t.Fatal("Alt key-up should be swallowed")
	}
	if !a.handleHookKeyUp('Z') {
		t.Fatal("mapped key-up should remain swallowed after Alt is released")
	}
}

func TestInspectHotkeyConflictsMarksWindowsAndDuplicateConflicts(t *testing.T) {
	hotkeys := []hotkeyConfig{
		{Combo: "Alt+Z", Action: hotkeyActionUndo, Enabled: true},
		{Combo: "Alt+S", Action: hotkeyActionSave, Enabled: true},
		{Combo: "Alt+Z", Action: hotkeyActionCopy, Enabled: true},
		{Combo: "Alt+X", Action: hotkeyActionCut, Enabled: false},
	}
	conflicts, messages := inspectHotkeyConflicts(hotkeys, func(_ int, _ uint, key uint) (bool, error) {
		return key == 'S', nil
	})

	if conflicts[0] != "配置重复" || conflicts[2] != "配置重复" {
		t.Fatalf("duplicate conflict statuses = %q, %q", conflicts[0], conflicts[2])
	}
	if conflicts[1] != "系统热键冲突" {
		t.Fatalf("Alt+S status = %q, want system conflict", conflicts[1])
	}
	if conflicts[3] != "未启用" {
		t.Fatalf("disabled hotkey status = %q, want disabled", conflicts[3])
	}
	if len(messages) != 2 {
		t.Fatalf("got %d conflict messages, want 2", len(messages))
	}
}

func TestInspectHotkeyConflictsReportsProbeErrors(t *testing.T) {
	conflicts, messages := inspectHotkeyConflicts(
		[]hotkeyConfig{{Combo: "Alt+C", Action: hotkeyActionCopy, Enabled: true}},
		func(_ int, _ uint, _ uint) (bool, error) {
			return false, errors.New("access denied")
		},
	)
	if conflicts[0] != "无法探测" {
		t.Fatalf("status = %q, want unavailable", conflicts[0])
	}
	if len(messages) != 1 || messages[0] != "Alt+C：暂时无法确认是否冲突" {
		t.Fatalf("messages = %#v, want a friendly unavailable message", messages)
	}
}

func TestHotkeyAlreadyRegisteredErrorIsRecognized(t *testing.T) {
	if !isHotkeyAlreadyRegistered(syscall.Errno(1409)) {
		t.Fatal("Windows hotkey-already-registered error should be recognized")
	}
}

func TestAddGameProcessEnablesGameModeAndDeduplicates(t *testing.T) {
	cfg := config{
		GameProcesses:   []string{"existinggame.exe"},
		GameModeEnabled: false,
	}

	added, process := addGameProcess(&cfg, `C:\Games\SampleGame\Game.exe`)
	if !added || process != "game.exe" {
		t.Fatalf("addGameProcess() = (%v, %q), want (true, %q)", added, process, "game.exe")
	}
	if !cfg.GameModeEnabled {
		t.Fatal("adding a game should enable game mode")
	}
	if len(cfg.GameProcesses) != 2 || cfg.GameProcesses[1] != "game.exe" {
		t.Fatalf("game process list = %#v", cfg.GameProcesses)
	}

	added, process = addGameProcess(&cfg, `D:\AnotherInstall\GAME.EXE`)
	if added || process != "game.exe" || len(cfg.GameProcesses) != 2 {
		t.Fatalf("duplicate add = (%v, %q), list %#v", added, process, cfg.GameProcesses)
	}
}

func TestAddGameProcessRejectsNonExecutable(t *testing.T) {
	cfg := config{}
	if added, _ := addGameProcess(&cfg, `C:\Games\readme.txt`); added {
		t.Fatal("non-executable file should not be added")
	}
}

func TestRemoveGameProcess(t *testing.T) {
	cfg := config{GameProcesses: []string{"first.exe", "second.exe", "third.exe"}}

	removed, ok := removeGameProcess(&cfg, 1)
	if !ok || removed != "second.exe" {
		t.Fatalf("removeGameProcess() = (%q, %v), want (%q, true)", removed, ok, "second.exe")
	}
	if got, want := strings.Join(cfg.GameProcesses, ","), "first.exe,third.exe"; got != want {
		t.Fatalf("remaining game processes = %q, want %q", got, want)
	}

	for _, index := range []int{-1, 2} {
		if removed, ok := removeGameProcess(&cfg, index); ok {
			t.Fatalf("removeGameProcess(index=%d) removed %q, want no removal", index, removed)
		}
	}
}
