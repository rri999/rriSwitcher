package main

import (
	"TcNo-Acc-Switcher/internal/paths"
	"TcNo-Acc-Switcher/internal/profileimage"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestServeCachedPortrait(t *testing.T) {
	paths.InitDataRoot(t.TempDir())
	dir, err := profileimage.ProfileDir("Epic Games")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	image, err := assets.ReadFile("ui/art/fox.png")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sample.png"), image, 0600); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		url  string
		code int
	}{{"/avatars/sample.png", 200}, {"/avatars/absent.png", 404}, {"/avatars/other.json", 404}, {"/avatars/../sample.png", 404}} {
		result := httptest.NewRecorder()
		serveAvatar(result, httptest.NewRequest(http.MethodGet, item.url, nil))
		if result.Code != item.code {
			t.Fatalf("%s: %d", item.url, result.Code)
		}
		if item.code == 200 && result.Body.String() != string(image) {
			t.Fatal("different image served")
		}
	}
}
