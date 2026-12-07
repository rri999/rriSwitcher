package updater

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func fakeExe(tag string) []byte {
	return append([]byte("MZ"+tag), bytes.Repeat([]byte{0x90}, 200<<10)...)
}

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{{"3.4.1", "3.5.0", true}, {"3.4.1", "3.4.1", false}, {"3.4.1", "3.4.0", false}, {"3.9.0", "3.10.0", true}, {"3.4.1", "v4.0", true}, {"3.4.1", "abc", false}}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q,%q)=%v", c.a, c.b, got)
		}
	}
}

func TestValidRepo(t *testing.T) {
	for repo, want := range map[string]bool{"elouan/rriSwitcher": true, "a/b/c": false, "": false, "a/": false, "a b/c": false, "../x": false} {
		if got := ValidRepo(repo); got != want {
			t.Errorf("ValidRepo(%q)=%v", repo, got)
		}
	}
}

func serve(t *testing.T, asset []byte, name string, digest string) *Client {
	t.Helper()
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/repos/o/r/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"tag_name":"v3.5.0","body":"Notes","assets":[{"name":"other.txt","size":3,"browser_download_url":"%s/dl/x"},{"name":%q,"size":%d,"browser_download_url":"%s/dl/a","digest":%q}]}`, srv.URL, name, len(asset), srv.URL, digest)
	})
	mux.HandleFunc("/dl/a", func(w http.ResponseWriter, r *http.Request) { w.Write(asset) })
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Client{Repo: "o/r", APIBase: srv.URL, allowHost: func(string) bool { return true }}
}

func sum(b []byte) string { h := sha256.Sum256(b); return "sha256:" + hex.EncodeToString(h[:]) }

func TestDownloadAndInstall(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "rriSwitcher.exe")
	os.WriteFile(target, fakeExe("old"), 0o755)
	asset := fakeExe("new")
	c := serve(t, asset, "rriSwitcher.exe", sum(asset))
	rel, err := c.Latest(context.Background())
	if err != nil || rel.Version != "3.5.0" || rel.AssetName != "rriSwitcher.exe" || rel.Notes != "Notes" {
		t.Fatalf("%+v %v", rel, err)
	}
	staged, err := c.Download(context.Background(), rel, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := Install(staged, target); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(target); !bytes.Equal(got, asset) {
		t.Fatal("target not replaced")
	}
	if got, _ := os.ReadFile(OldPath(target)); !bytes.HasPrefix(got, []byte("MZold")) {
		t.Fatal("old not kept")
	}
	Rollback(target)
	if got, _ := os.ReadFile(target); !bytes.HasPrefix(got, []byte("MZold")) {
		t.Fatal("rollback failed")
	}
	Cleanup(target)
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("leftovers: %v", entries)
	}
}

func TestBadDigest(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "rriSwitcher.exe")
	asset := fakeExe("new")
	c := serve(t, asset, "rriSwitcher.exe", "sha256:"+hex.EncodeToString(make([]byte, 32)))
	rel, _ := c.Latest(context.Background())
	if _, err := c.Download(context.Background(), rel, target, nil); err == nil {
		t.Fatal("expected digest error")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("leftovers: %v", entries)
	}
}

func TestNotAProgram(t *testing.T) {
	dir := t.TempDir()
	c := serve(t, []byte("hello"), "rriSwitcher.exe", "")
	rel, _ := c.Latest(context.Background())
	if _, err := c.Download(context.Background(), rel, filepath.Join(dir, "rriSwitcher.exe"), nil); err == nil {
		t.Fatal("expected invalid program error")
	}
}

func TestZipAsset(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("rriSwitcher-3.5.0/rriSwitcher.exe")
	w.Write(fakeExe("zip"))
	zw.Close()
	dir := t.TempDir()
	target := filepath.Join(dir, "rriSwitcher.exe")
	c := serve(t, buf.Bytes(), "rriSwitcher-3.5.0.zip", sum(buf.Bytes()))
	rel, err := c.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	staged, err := c.Download(context.Background(), rel, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(staged); !bytes.HasPrefix(got, []byte("MZzip")) {
		t.Fatal("zip content not extracted")
	}
}

func TestRefusesForeignHost(t *testing.T) {
	c := &Client{Repo: "o/r"}
	_, err := c.Download(context.Background(), &Release{URL: "https://evil.example/rriSwitcher.exe", AssetName: "rriSwitcher.exe"}, filepath.Join(t.TempDir(), "rriSwitcher.exe"), nil)
	if err == nil {
		t.Fatal("expected refusal")
	}
	_, err = c.Download(context.Background(), &Release{URL: "http://github.com/x/rriSwitcher.exe", AssetName: "rriSwitcher.exe"}, filepath.Join(t.TempDir(), "rriSwitcher.exe"), nil)
	if err == nil {
		t.Fatal("expected http refusal")
	}
}
