package backupkeep

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDue(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	week := 7 * 24 * time.Hour
	cases := []struct {
		name   string
		newest time.Time
		want   bool
	}{
		{"aucune sauvegarde", time.Time{}, true},
		{"récente", now.Add(-time.Hour), false},
		{"échéance exacte", now.Add(-week), true},
		{"ancienne", now.Add(-2 * week), true},
		{"horloge en avance", now.Add(time.Hour), true},
	}
	for _, c := range cases {
		if got := Due(c.newest, now, week); got != c.want {
			t.Errorf("%s : %v au lieu de %v", c.name, got, c.want)
		}
	}
}

func TestPruneKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for i, name := range []string{"Auto-a.relais-backup", "Auto-b.relais-backup", "Auto-c.relais-backup", "Auto-d.relais-backup", "autre.txt", "Manuel.relais-backup"} {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, base.Add(time.Duration(i)*time.Hour), base.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if got := Prune(dir, "Auto-", ".relais-backup", 2); got != 2 {
		t.Fatalf("%d fichiers supprimés au lieu de 2", got)
	}
	for _, name := range []string{"Auto-c.relais-backup", "Auto-d.relais-backup", "autre.txt", "Manuel.relais-backup"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s ne devait pas être supprimé", name)
		}
	}
	if !Newest(dir, "Auto-", ".relais-backup").Equal(base.Add(3 * time.Hour)) {
		t.Fatal("le plus récent est incorrect")
	}
	if Prune(filepath.Join(dir, "absent"), "Auto-", ".relais-backup", 2) != 0 {
		t.Fatal("un dossier absent ne supprime rien")
	}
}
