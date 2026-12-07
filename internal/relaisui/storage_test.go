package relaisui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorageClearRetainsSessions(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"Interface/EBWebView/Default/Cache/Cache_Data/a", "Interface/EBWebView/Default/Cookies", "UserData/session"} {
		file := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	before, err := storageAt(root, false)
	if err != nil || before.Total != 12 || before.Cache != 4 {
		t.Fatal(before, err)
	}
	after, err := storageAt(root, true)
	if err != nil || after.Total != 8 || after.Freed != 4 || after.Cache != 0 {
		t.Fatal(after, err)
	}
}
