package relaisui

import (
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/settingsfile"
	"encoding/json"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestListFromPreviousRelais(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	t.Setenv("APPDATA", base)
	old := filepath.Join(base, "RelaisEpic", "TcNo-4.0.9")
	data := platform.PortableUserDataDir(old)
	accounts := filepath.Join(data, "LoginCache", "Epic Games")
	if err := os.MkdirAll(accounts, 0700); err != nil {
		t.Fatal(err)
	}
	// Synthetic catalogue reads only a plain fixture inside the temporary profile.
	catalogue := []byte(`{"Platforms":{"Riot Games":{"Identifiers":["riot"],"ExeLocationDefault":"%LocalAppData%\\riot-test.exe","UniqueIdMethod":"CREATE_ID_FILE","UniqueIdFile":"%LocalAppData%\\riot-id.txt","LoginFiles":{"%LocalAppData%\\riot-id.txt":"riot-id.txt","%LocalAppData%\\sample.txt":"sample.txt"},"AllFilesRequired":true,"PathListToClear":["SAME_AS_LOGIN_FILES"],"ExesToEnd":["RelaisUnitTestRiot.exe"]},"Epic Games":{"Identifiers":["eg"],"ExeLocationDefault":"%LocalAppData%\\mock.exe","UniqueIdMethod":"CREATE_ID_FILE","UniqueIdFile":"%LocalAppData%\\mock-id.txt"}}}`)
	var defs struct{ Platforms map[string]json.RawMessage }
	if err := json.Unmarshal(catalogue, &defs); err != nil {
		t.Fatal(err)
	}
	defs.Platforms[classicEpic] = defs.Platforms[riot]
	catalogue, _ = json.Marshal(defs)
	platform.SetEmbeddedPlatformsJSON(catalogue)
	if err := os.WriteFile(filepath.Join(accounts, "ids.json"), []byte(`{"ids":{"11111111111111111111111111111111":"Joueur test"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	root, err := platform.ResolveExeDir()
	if err != nil || root != old {
		t.Fatalf("store = %q, err = %v", root, err)
	}
	if err := platform.InitDataPaths(root); err != nil {
		t.Fatal(err)
	}
	service := New("rriSwitcher-QA")
	if _, err := service.PreviewSave(epic); err == nil || err.Error() != "Aucune session Aperçu trouvée. Si vous utilisez le lanceur classique, sélectionnez Classique sur la page Epic Games." {
		t.Fatalf("missing preview session: %v", err)
	}
	rows, err := service.List()
	if err != nil || len(rows) != 1 || rows[0].Name != "Joueur test" {
		t.Fatalf("read prior store: %#v, %v", rows, err)
	}

	t.Run("launcher routing", func(t *testing.T) { checkLauncherRouting(t, service, base, data) })
	t.Run("account appearance", func(t *testing.T) { checkAccountAppearance(t, service, rows[0].ID, accounts) })

	legacy := filepath.Join(root, "relais-preferences.json")
	if err := os.WriteFile(legacy, []byte(`{"theme":"light","language":"en","size":"large"}`), 0600); err != nil {
		t.Fatal(err)
	}
	prefs, err := service.Preferences()
	if err != nil || prefs.Theme != "light" || prefs.Size != "large" || prefs.Language != "en" || prefs.View != nil {
		t.Fatalf("legacy preferences: %+v %v", prefs, err)
	}
	if err = service.RemoveAccount(epic, rows[0].ID); err != nil {
		t.Fatal(err)
	}
	remaining, err := service.ListLauncher(epic)
	if err != nil || len(remaining) != 1 || remaining[0].ID == rows[0].ID {
		t.Fatal("Epic removal", err)
	}
	registration := memoryRegistration("previous-version.exe")
	service.startup = &registration
	ReconcileStartup(service)
	if warning := service.StartupWarning(); warning != "" {
		t.Fatal(warning)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if string(registration) != windows.ComposeCommandLine([]string{exe, "-tray"}) {
		t.Fatal("missing tray command after upgrade")
	}
	if enabled, err := service.Autostart(); err != nil || !enabled {
		t.Fatalf("startup setting: %v %v", enabled, err)
	}
	if !TrayEnabled(prefs) {
		t.Fatal("existing profile should retain tray mode")
	}
	trayApplied := true
	ObserveTrayMode(service, func(enabled bool) { trayApplied = enabled })
	prefs.View = &platform.RelaisView{TrayDisabled: true, Platforms: []string{"Battle.net"}, Expanded: true, ReadNotes: "3.1.0", Avatars: map[string]int{"demo": 2}}
	if err := service.platform.SetPlatformExePath("Epic Games", "test-launcher.exe"); err != nil {
		t.Fatal(err)
	}
	if err := service.SavePreferences(prefs); err != nil {
		t.Fatal(err)
	}
	if trayApplied {
		t.Fatal("disabling tray did not reach native callback")
	}
	path, ok := settingsfile.Discover(root)
	if !ok {
		t.Fatal("missing engine settings")
	}
	dataJSON, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var engine platform.AppSettings
	if err = json.Unmarshal(dataJSON, &engine); err != nil {
		t.Fatal(err)
	}
	if engine.Language != "en-US" || engine.InterfaceScale != 1.12 || engine.PlatformExePaths["Epic Games"] != "test-launcher.exe" {
		t.Fatalf("engine settings: %+v", engine)
	}
	if err := os.WriteFile(legacy, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	reloaded, err := New("rriSwitcher-QA").Preferences()
	if err != nil || !reflect.DeepEqual(reloaded, prefs) {
		t.Fatalf("preferences after restart: %+v %v", reloaded, err)
	}

	if err := service.SetAutostart(false); err != nil {
		t.Fatal(err)
	}
	if enabled, err := service.Autostart(); err != nil || enabled || string(registration) != "" {
		t.Fatal("startup disable did not clear setting and command")
	}
}

type memoryRegistration string

func (r *memoryRegistration) read() (string, error) { return string(*r), nil }
func (r *memoryRegistration) write(command string) error {
	*r = memoryRegistration(command)
	return nil
}
