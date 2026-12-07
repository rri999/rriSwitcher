package relaisui

import (
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/steam"
	"os"
	"path/filepath"
	"testing"
)

func checkLauncherRouting(t *testing.T, s *Service, base, data string) {
	dir := filepath.Join(base, "steam-test")
	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(dir, "steam.exe"), "fixture")
	write(steam.LoginUsersPath(dir), `"users" { "76561198000000001" { "AccountName" "one" "PersonaName" "Premier" "AutoLogin" "1" } "76561198000000002" { "AccountName" "two" "PersonaName" "Second" "AutoLogin" "0" } }`)
	if err := steam.UpdateSettings(func(st *steam.Settings) error { st.FolderPath = dir; return nil }); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListLauncher("Steam")
	if err != nil || len(rows) != 2 || rows[0].Name != "Premier" || !rows[0].Active || rows[1].Active {
		t.Fatalf("Steam rows: %+v %v", rows, err)
	}
	if err = s.SaveLauncherOrder("Steam", []string{rows[1].ID, rows[0].ID}); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListLauncher("Steam")
	if err != nil || rows[0].Name != "Second" {
		t.Fatal("order not restored", err)
	}
	write(filepath.Join(data, "LoginCache", riot, "ids.json"), `{"ids":{"12345678123456781234567812345678":"Riot test"}}`)
	rows, err = s.ListLauncher(riot)
	if err != nil || len(rows) != 1 || rows[0].Platform != riot || rows[0].Name != "Riot test" {
		t.Fatalf("Riot rows: %+v %v", rows, err)
	}
	// Exercise a local save and restore with a plain text fixture. No launcher is started.
	write(filepath.Join(base, "riot-test.exe"), "fixture")
	if err := s.platform.SetPlatformExePath(riot, filepath.Join(base, "riot-test.exe")); err != nil {
		t.Fatal(err)
	}
	settings := platform.DefaultPlatformSettings()
	settings.AutoStart = false
	if err := platform.SavePlatformSettings(riot, settings); err != nil {
		t.Fatal(err)
	}
	t.Run("classic Epic keeps separate profiles", func(t *testing.T) {
		if err := platform.SavePlatformSettings(classicEpic, settings); err != nil {
			t.Fatal(err)
		}
		const firstID = "11111111111111111111111111111111"
		for _, v := range []struct{ id, name string }{{firstID, "Classique A"}, {"22222222222222222222222222222222", "Classique B"}} {
			write(filepath.Join(base, "riot-id.txt"), v.id)
			write(filepath.Join(base, "sample.txt"), v.name)
			p, err := s.PreviewSave(classicEpic)
			if err != nil || p.ID != v.id {
				t.Fatal("classic preview", p, err)
			}
			if _, err = s.ConfirmSave(classicEpic, p.ID, v.name, false); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.LauncherAction(classicEpic, "switch", firstID, ""); err != nil {
			t.Fatal(err)
		}
		contents, err := os.ReadFile(filepath.Join(base, "sample.txt"))
		if err != nil || string(contents) != "Classique A" {
			t.Fatal("classic switch", err)
		}
		classicRows, err := s.ListLauncher(classicEpic)
		if err != nil || len(classicRows) != 2 {
			t.Fatal("classic list", classicRows, err)
		}
		previewRows, err := s.ListLauncher(epic)
		if err != nil || len(previewRows) != 1 || previewRows[0].Name != "Joueur test" {
			t.Fatal("preview profiles changed", previewRows, err)
		}
	})
	const first = "33333333333333333333333333333333"
	write(filepath.Join(base, "riot-id.txt"), first)
	write(filepath.Join(base, "sample.txt"), "alpha")
	preview, err := s.PreviewSave(riot)
	if err != nil || preview.ID != first || preview.SavedName != "" {
		t.Fatal("new profile preview", preview, err)
	}
	if _, err := s.ConfirmSave(riot, preview.ID, "Alpha", false); err != nil {
		t.Fatal(err)
	}
	preview, err = s.PreviewSave(riot)
	if err != nil || preview.SavedName != "Alpha" {
		t.Fatal("saved profile preview", preview, err)
	}
	if _, err = s.ConfirmSave(riot, first, "Duplicate", false); err == nil {
		t.Fatal("accepted duplicate")
	}
	if _, err = s.ConfirmSave(riot, first, "Duplicate", true); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListLauncher(riot)
	if err != nil || len(rows) != 2 {
		t.Fatal("duplicate profile after refresh", rows, err)
	}
	for _, a := range rows {
		if a.ID == first && a.Name != "Alpha" {
			t.Fatal("refresh renamed profile")
		}
	}
	write(filepath.Join(base, "riot-id.txt"), "44444444444444444444444444444444")
	if _, err = s.ConfirmSave(riot, first, "Alpha", true); err == nil {
		t.Fatal("accepted stale preview")
	}
	write(filepath.Join(base, "sample.txt"), "beta")
	if _, err := s.LauncherAction(riot, "save", "", "Beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LauncherAction(riot, "switch", first, ""); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(filepath.Join(base, "sample.txt"))
	if err != nil || string(content) != "alpha" {
		t.Fatalf("restored fixture %q %v", content, err)
	}
	if err = s.RemoveAccount(riot, first); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListLauncher(riot)
	if err != nil || len(rows) != 2 {
		t.Fatalf("Riot after removal: %v %v", rows, err)
	}
	for _, a := range rows {
		if a.ID == first {
			t.Fatal("removed Riot account still present")
		}
	}
	if content, err = os.ReadFile(filepath.Join(base, "sample.txt")); err != nil || string(content) != "alpha" {
		t.Fatal("live session changed")
	}
	const sid = "76561198000000001"
	before, err := os.ReadFile(steam.LoginUsersPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err = s.RemoveAccount("Steam", sid); err != nil {
		t.Fatal(err)
	}
	rows, err = New("rriSwitcher-QA").ListLauncher("Steam")
	if err != nil || len(rows) != 1 || rows[0].ID == sid {
		t.Fatal("Steam removal not persisted", err)
	}
	after, err := os.ReadFile(steam.LoginUsersPath(dir))
	if err != nil || string(before) != string(after) {
		t.Fatal("Steam file changed")
	}
	if err = s.ShowSteamAccount(sid); err != nil {
		t.Fatal(err)
	}
	rows, err = s.ListLauncher("Steam")
	if err != nil || len(rows) != 2 {
		t.Fatal("Steam account not restored")
	}
	if _, err = s.LauncherAction("Steam", "switch", "absent", ""); err == nil {
		t.Fatal("unknown target accepted")
	}
}
