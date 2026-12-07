package relaisui

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/profileimage"
)

func checkAccountAppearance(t *testing.T, service *Service, id, accountsDir string) {
	t.Helper()
	const other = "22222222222222222222222222222222"
	ids, err := json.Marshal(map[string]any{"ids": map[string]string{id: "Joueur test", other: "Deuxième compte"}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(accountsDir, "ids.json"), ids, 0600); err != nil {
		t.Fatal(err)
	}
	var imageBytes bytes.Buffer
	if err = png.Encode(&imageBytes, image.NewRGBA(image.Rect(0, 0, 160, 160))); err != nil {
		t.Fatal(err)
	}
	dir, err := profileimage.ProfileDir(epic)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, id+".png"), imageBytes.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	style := platform.AccountAppearance{Banner: "gradient", Start: "#123abc", End: "#dcba21", Portrait: "data:image/png;base64," + base64.StdEncoding.EncodeToString(imageBytes.Bytes())}
	if err = service.SaveAppearance(epic, id, style); err != nil {
		t.Fatal(err)
	}
	if err = service.SaveAppearance(epic, "absent", style); err == nil {
		t.Fatal("unknown account accepted")
	}
	if err = service.SaveAppearance("Steam", id, style); err == nil {
		t.Fatal("unavailable platform accepted")
	}
	check := func(expected platform.AccountAppearance) {
		t.Helper()
		rows, err := New("rriSwitcher-QA").List()
		if err != nil || len(rows) != 2 {
			t.Fatalf("accounts: %d %v", len(rows), err)
		}
		for _, row := range rows {
			if row.ID == id && (row.Appearance != expected || row.Image != "/avatars/"+id+".png") {
				t.Fatal("appearance or provider image lost")
			}
			if row.ID == other && row.Appearance != (platform.AccountAppearance{}) {
				t.Fatal("modified another account")
			}
		}
	}
	check(style)
	broken := style
	broken.Portrait = "data:image/png;base64,AAAA"
	if err = service.SaveAppearance(epic, id, broken); err == nil {
		t.Fatal("invalid image accepted")
	}
	broken = style
	broken.End = "transparent"
	if err = service.SaveAppearance(epic, id, broken); err == nil {
		t.Fatal("invalid gradient accepted")
	}
	check(style)
	plain := platform.AccountAppearance{Banner: "none"}
	if err = service.SaveAppearance(epic, id, plain); err != nil {
		t.Fatal(err)
	}
	check(plain)
	if err = service.SaveAppearance(epic, id, platform.AccountAppearance{}); err != nil {
		t.Fatal(err)
	}
	check(platform.AccountAppearance{})
}
