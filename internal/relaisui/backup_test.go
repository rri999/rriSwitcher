package relaisui

import "testing"

func TestClassifyEntry(t *testing.T) {
	cases := []struct {
		name         string
		version      int
		id, kind, at string
	}{
		{"settings.json", 1, "epic", "state", ""},
		{"LoginCache/ids.json", 1, "epic", "cache", "ids.json"},
		{"LoginCache/a/b.dat", 1, "epic", "cache", "a/b.dat"},
		{"epic/state.json", 2, "epic", "state", ""},
		{"riot/LoginCache/ids.json", 2, "riot", "cache", "ids.json"},
		{"steam/state.json", 2, "steam", "state", ""},
		{"settings.json", 2, "", "", ""},
		{"epic/autre.txt", 2, "", "", ""},
		{"fichier.txt", 1, "", "", ""},
		{"fichier.txt", 2, "", "", ""},
	}
	for _, c := range cases {
		id, kind, rel := classifyEntry(c.name, c.version)
		if id != c.id || kind != c.kind || rel != c.at {
			t.Errorf("%s (v%d) : %q %q %q", c.name, c.version, id, kind, rel)
		}
	}
}

func TestBackupLaunchersAreKnown(t *testing.T) {
	seen := map[string]bool{}
	for _, l := range backupLaunchers {
		if l.id == "" || seen[l.id] || !supported(l.key) {
			t.Errorf("lanceur de sauvegarde invalide : %+v", l)
		}
		seen[l.id] = true
	}
	if !seen["epic"] {
		t.Error("Epic doit rester dans les sauvegardes (compatibilité version 1)")
	}
}
