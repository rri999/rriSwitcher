// Package updater checks GitHub releases and replaces the running executable.
// It only depends on the standard library so that it can be tested anywhere.
package updater

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	maxDownload = 200 << 20
	maxAPIBody  = 4 << 20
)

// Release is the newest published version and the file to install.
type Release struct {
	Version   string `json:"version"`
	Notes     string `json:"notes"`
	AssetName string `json:"assetName"`
	URL       string `json:"-"`
	Size      int64  `json:"size"`
	SHA256    string `json:"-"`
}

// Client talks to the GitHub REST API for one repository ("owner/name").
type Client struct {
	Repo      string
	UserAgent string
	APIBase   string
	HTTP      *http.Client

	allowHost func(host string) bool
}

func (c *Client) api() string {
	if c.APIBase != "" {
		return strings.TrimRight(c.APIBase, "/")
	}
	return "https://api.github.com"
}

func (c *Client) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{}
}

func (c *Client) hostAllowed(host string) bool {
	if c.allowHost != nil {
		return c.allowHost(host)
	}
	host = strings.ToLower(host)
	return host == "github.com" || host == "api.github.com" || strings.HasSuffix(host, ".githubusercontent.com")
}

// ValidRepo reports whether value looks like "owner/name".
func ValidRepo(value string) bool {
	owner, name, ok := strings.Cut(value, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return false
	}
	for _, part := range []string{owner, name} {
		if part == "." || part == ".." {
			return false
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
				return false
			}
		}
	}
	return true
}

type apiRelease struct {
	Tag        string `json:"tag_name"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name   string `json:"name"`
		Size   int64  `json:"size"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// ErrNoRelease means the repository has no published release yet.
var ErrNoRelease = errors.New("Aucune version n’est encore publiée sur GitHub.")

// Latest returns the newest published release that carries rriSwitcher.exe (or a zip holding it).
func (c *Client) Latest(ctx context.Context) (*Release, error) {
	if !ValidRepo(c.Repo) {
		return nil, errors.New("Le dépôt GitHub des mises à jour n’est pas configuré.")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.api()+"/repos/"+c.Repo+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", c.agent())
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, errors.New("Impossible de joindre GitHub. Vérifiez votre connexion.")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, ErrNoRelease
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		return nil, errors.New("GitHub limite temporairement les vérifications. Réessayez plus tard.")
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("GitHub a répondu avec l’erreur %d.", resp.StatusCode)
	}
	var raw apiRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxAPIBody)).Decode(&raw); err != nil {
		return nil, errors.New("Réponse de GitHub illisible.")
	}
	if raw.Draft || raw.Prerelease {
		return nil, ErrNoRelease
	}
	version := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw.Tag), "v"), "V")
	if _, ok := parseVersion(version); !ok {
		return nil, errors.New("Le numéro de version publié sur GitHub est invalide.")
	}
	release := &Release{Version: version, Notes: strings.TrimSpace(raw.Body)}
	if r := []rune(release.Notes); len(r) > 1500 {
		release.Notes = string(r[:1500]) + "…"
	}
	best := -1
	for _, asset := range raw.Assets {
		name := strings.ToLower(asset.Name)
		rank := -1
		switch {
		case name == "rriswitcher.exe":
			rank = 2
		case strings.HasPrefix(name, "rriswitcher") && !strings.Contains(name,"sources") && strings.HasSuffix(name, ".zip"):
			rank = 1
		}
		if rank > best && asset.Size > 0 && asset.Size <= maxDownload {
			best = rank
			release.AssetName, release.URL, release.Size = asset.Name, asset.URL, asset.Size
			release.SHA256 = strings.ToLower(strings.TrimPrefix(asset.Digest, "sha256:"))
			if !strings.HasPrefix(asset.Digest, "sha256:") {
				release.SHA256 = ""
			}
		}
	}
	if best < 0 {
		return nil, errors.New("La version publiée ne contient pas rriSwitcher.exe.")
	}
	return release, nil
}

func (c *Client) agent() string {
	if c.UserAgent != "" {
		return c.UserAgent
	}
	return "rriSwitcher-updater"
}

func parseVersion(value string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(value, ".")
	if len(parts) < 1 || len(parts) > 3 {
		return out, false
	}
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 1_000_000 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Newer reports whether candidate is a higher version than current.
func Newer(current, candidate string) bool {
	a, okA := parseVersion(strings.TrimPrefix(current, "v"))
	b, okB := parseVersion(strings.TrimPrefix(candidate, "v"))
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return b[i] > a[i]
		}
	}
	return false
}

// StagedPath is where a verified download waits for the restart.
func StagedPath(target string) string { return target + ".new" }

// OldPath is where the previous executable is kept during the swap.
func OldPath(target string) string { return target + ".old" }

// Download fetches the release into StagedPath(target), checks it and returns that path.
func (c *Client) Download(ctx context.Context, rel *Release, target string, progress func(done, total int64)) (string, error) {
	u, err := url.Parse(rel.URL)
	if err != nil || u.Scheme != "https" && c.allowHost == nil || !c.hostAllowed(u.Hostname()) {
		return "", errors.New("Adresse de téléchargement refusée.")
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.agent())
	req.Header.Set("Accept", "application/octet-stream")
	hc := *c.client()
	hc.CheckRedirect = func(next *http.Request, via []*http.Request) error {
		if len(via) > 5 || next.URL.Scheme != "https" && c.allowHost == nil || !c.hostAllowed(next.URL.Hostname()) {
			return errors.New("redirection refusée")
		}
		return nil
	}
	resp, err := hc.Do(req)
	if err != nil {
		return "", errors.New("Le téléchargement de la mise à jour a échoué.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Le téléchargement a échoué (erreur %d).", resp.StatusCode)
	}
	dir := filepath.Dir(target)
	part, err := os.CreateTemp(dir, ".relais-update-*.part")
	if err != nil {
		return "", errors.New("rriSwitcher ne peut pas écrire dans son dossier : déplace-le dans un dossier modifiable pour utiliser la mise à jour automatique.")
	}
	partPath := part.Name()
	defer os.Remove(partPath)
	hash := sha256.New()
	total := resp.ContentLength
	if total <= 0 {
		total = rel.Size
	}
	var done int64
	buf := make([]byte, 64<<10)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if done += int64(n); done > maxDownload {
				part.Close()
				return "", errors.New("Le fichier de mise à jour est trop volumineux.")
			}
			hash.Write(buf[:n])
			if _, err := part.Write(buf[:n]); err != nil {
				part.Close()
				return "", err
			}
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			part.Close()
			return "", errors.New("Le téléchargement a été interrompu.")
		}
	}
	if err := part.Close(); err != nil {
		return "", err
	}
	if rel.SHA256 != "" && hex.EncodeToString(hash.Sum(nil)) != rel.SHA256 {
		return "", errors.New("Le fichier téléchargé est corrompu (empreinte SHA-256 différente).")
	}
	exe := partPath
	if strings.HasSuffix(strings.ToLower(rel.AssetName), ".zip") {
		exe, err = extractExe(partPath, dir)
		if err != nil {
			return "", err
		}
		defer os.Remove(exe)
	}
	if err := checkExecutable(exe); err != nil {
		return "", err
	}
	staged := StagedPath(target)
	_ = os.Remove(staged)
	if err := os.Rename(exe, staged); err != nil {
		return "", err
	}
	return staged, nil
}

func extractExe(zipPath, dir string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", errors.New("L’archive de mise à jour est illisible.")
	}
	defer r.Close()
	for _, f := range r.File {
		if f.FileInfo().IsDir() || !strings.EqualFold(filepath.Base(strings.ReplaceAll(f.Name, "\\", "/")), "rriswitcher.exe") {
			continue
		}
		if f.UncompressedSize64 == 0 || f.UncompressedSize64 > maxDownload {
			break
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		out, err := os.CreateTemp(dir, ".relais-update-*.exe")
		if err != nil {
			rc.Close()
			return "", err
		}
		n, err := io.Copy(out, io.LimitReader(rc, int64(f.UncompressedSize64)+1))
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil || n > int64(f.UncompressedSize64) {
			os.Remove(out.Name())
			return "", errors.New("L’archive de mise à jour est invalide.")
		}
		return out.Name(), nil
	}
	return "", errors.New("L’archive de mise à jour ne contient pas rriSwitcher.exe.")
}

func checkExecutable(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	head := make([]byte, 2)
	info, serr := f.Stat()
	if _, err := io.ReadFull(f, head); err != nil || serr != nil || string(head) != "MZ" || info.Size() < 100<<10 {
		return errors.New("Le fichier téléchargé n’est pas un programme Windows valide.")
	}
	return nil
}

// Install swaps the staged executable in place of target. The old one is kept
// beside it so that Rollback can restore it. Windows lets a running program be
// renamed, which is what makes replacing the live executable possible.
func Install(staged, target string) error {
	if err := checkExecutable(staged); err != nil {
		return err
	}
	old := OldPath(target)
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errors.New("L’ancienne version est encore utilisée. Fermez les autres fenêtres rriSwitcher et réessayez.")
	}
	if err := os.Rename(target, old); err != nil {
		return errors.New("rriSwitcher ne peut pas se remplacer : son dossier est protégé en écriture.")
	}
	if err := os.Rename(staged, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	return nil
}

// Rollback puts the previous executable back after a failed restart.
func Rollback(target string) {
	old := OldPath(target)
	if _, err := os.Stat(old); err != nil {
		return
	}
	_ = os.Remove(target + ".bad")
	if os.Rename(target, target+".bad") == nil {
		if os.Rename(old, target) != nil {
			_ = os.Rename(target+".bad", target)
		} else {
			_ = os.Remove(target + ".bad")
		}
	}
}

// Cleanup removes leftovers of a previous update. Errors are not important.
func Cleanup(target string) {
	_ = os.Remove(OldPath(target))
	_ = os.Remove(target + ".bad")
	if matches, err := filepath.Glob(filepath.Join(filepath.Dir(target), ".relais-update-*")); err == nil {
		for _, m := range matches {
			_ = os.Remove(m)
		}
	}
}
