package relaisui

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"TcNo-Acc-Switcher/internal/backupcrypt"
	"TcNo-Acc-Switcher/internal/backupkeep"
	"TcNo-Acc-Switcher/internal/basic"
	"TcNo-Acc-Switcher/internal/fsutil"
	"TcNo-Acc-Switcher/internal/i18n"
	"TcNo-Acc-Switcher/internal/paths"
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/security"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	backupExt       = ".relais-backup"
	backupFormat    = "relais-backup"
	backupVersion   = 2
	maxBackupBytes  = 512 << 20
	maxBackupFiles  = 20000
	maxBackupConfig = 8 << 20
	cacheFolder     = "LoginCache/"
	safetyPrefix    = "Avant-restauration-"
	safetyKeep      = 5
)

// backupLaunchers lists what a backup can hold. Epic, Epic Classic and Riot keep
// their sessions in the engine's LoginCache; Steam keeps them in its own client,
// so only rriSwitcher' notes and appearances travel for it.
var backupLaunchers = []struct {
	id, key string
	cache   bool
}{
	{"epic", epic, true},
	{"classic", classicEpic, true},
	{"riot", riot, true},
	{"steam", "Steam", false},
	{"battlenet", "Battle.net", true},
	{"ea", "EA app", true},
	{"ubisoft", "Ubisoft Connect", true},
	{"gog", "GOG Galaxy", true},
}

var errNoAccounts = errors.New("Aucun compte enregistré à sauvegarder.")

type backupManifest struct {
	Format     string   `json:"format"`
	Version    int      `json:"version"`
	AppVersion string   `json:"relais"`
	Created    string   `json:"created"`
	Launcher   string   `json:"launcher,omitempty"` // version 1: Epic only
	Launchers  []string `json:"launchers,omitempty"`
	Accounts   int      `json:"accounts"`
}

// exclusive keeps a backup or restore from overlapping a switch or a save.
func (s *Service) exclusive(fn func() error) error {
	if !s.busy.CompareAndSwap(false, true) {
		return errors.New("Une opération est déjà en cours.")
	}
	defer s.busy.Store(false)
	s.mu.Lock()
	defer s.mu.Unlock()
	return fn()
}

func backupReady() error {
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	if security.SavedAccountDataEncrypted() {
		return errors.New("Les comptes enregistrés sont chiffrés : la sauvegarde et la restauration ne sont pas disponibles pour le moment.")
	}
	return nil
}

// ExportBackup writes the saved sessions, tags, notes, appearances and preferences of every
// launcher into one file, encrypted when a password is given. It returns the chosen path, or an
// empty string when the person cancelled the dialog.
func (s *Service) ExportBackup(password string) (string, error) {
	if err := backupReady(); err != nil {
		return "", err
	}
	name := "rriSwitcher-" + time.Now().Format("2006-01-02") + backupExt
	path, err := application.Get().Dialog.SaveFile().SetFilename(name).AddFilter("Sauvegarde rriSwitcher", "*"+backupExt).PromptForSingleSelection()
	if err != nil || path == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(path), backupExt) {
		path += backupExt
	}
	err = s.exclusive(func() error { return s.writeBackup(path, password) })
	if err != nil {
		return "", err
	}
	return path, nil
}

// buildBackup assembles the zip in memory and returns it with the number of accounts it holds.
func (s *Service) buildBackup() ([]byte, int, error) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	add := func(name string, data []byte) error {
		w, err := archive.Create(name)
		if err == nil {
			_, err = w.Write(data)
		}
		return err
	}
	var included []string
	total, files := 0, 0
	for _, launcher := range backupLaunchers {
		state, err := s.platform.ExportRelaisState(launcher.key)
		if err != nil {
			return nil, 0, err
		}
		if launcher.cache {
			dir, err := paths.LoginCacheDir(launcher.key)
			if err != nil {
				return nil, 0, err
			}
			if info, err := os.Stat(filepath.Join(dir, "ids.json")); err != nil || !info.Mode().IsRegular() {
				continue
			}
			accounts, err := s.core.GetAccountsList(launcher.key)
			if err != nil {
				return nil, 0, err
			}
			total += len(accounts)
			err = filepath.WalkDir(dir, func(p string, entry fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if !entry.Type().IsRegular() {
					return nil // directories are recreated from file paths; links are never followed
				}
				if files++; files > maxBackupFiles || buffer.Len() > maxBackupBytes {
					return errors.New("Les comptes enregistrés sont trop volumineux pour une sauvegarde.")
				}
				rel, err := filepath.Rel(dir, p)
				if err != nil {
					return err
				}
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				return add(launcher.id+"/"+cacheFolder+filepath.ToSlash(rel), data)
			})
			if err != nil {
				return nil, 0, err
			}
		} else if len(state.Appearance) == 0 && len(state.Notes) == 0 {
			continue
		}
		raw, err := json.Marshal(state)
		if err != nil {
			return nil, 0, err
		}
		if err := add(launcher.id+"/state.json", raw); err != nil {
			return nil, 0, err
		}
		included = append(included, launcher.id)
	}
	// Steam alone is not worth a backup: it holds no session.
	if total == 0 {
		return nil, 0, errNoAccounts
	}
	manifest, _ := json.Marshal(backupManifest{Format: backupFormat, Version: backupVersion, AppVersion: Version, Created: time.Now().UTC().Format(time.RFC3339), Launchers: included, Accounts: total})
	if err := add("manifest.json", manifest); err != nil {
		return nil, 0, err
	}
	if err := archive.Close(); err != nil {
		return nil, 0, err
	}
	return buffer.Bytes(), total, nil
}

func (s *Service) writeBackup(path, password string) error {
	data, _, err := s.buildBackup()
	if err != nil {
		return err
	}
	if password != "" {
		if data, err = backupcrypt.Encrypt(data, password); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, 0o600)
}

// ImportBackup replaces the saved accounts and rriSwitcher settings with those of a backup file.
// It returns the number of accounts restored, or 0 when the person cancelled the dialog.
func (s *Service) ImportBackup(password string) (int, error) {
	if err := backupReady(); err != nil {
		return 0, err
	}
	path, err := application.Get().Dialog.OpenFile().SetTitle("Importer une sauvegarde rriSwitcher").AddFilter("Sauvegarde rriSwitcher", "*"+backupExt).PromptForSingleSelection()
	if err != nil || path == "" {
		return 0, err
	}
	count := 0
	err = s.exclusive(func() (err error) { count, err = s.restoreBackup(path, password); return })
	return count, err
}

func readZipEntry(file *zip.File, limit int64) ([]byte, error) {
	rc, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = errors.New("entrée trop volumineuse")
	}
	return data, err
}

// backupPart is what one launcher contributes to a backup file.
type backupPart struct {
	key   string
	cache bool
	state *zip.File
	files []*zip.File // LoginCache entries, names relative to the cache folder
	names []string
}

// classifyEntry maps a zip entry to its launcher part. Version 1 files hold Epic only, at the root.
func classifyEntry(name string, version int) (id, kind, rel string) {
	if version == 1 {
		if name == "settings.json" {
			return "epic", "state", ""
		}
		if rest, ok := strings.CutPrefix(name, cacheFolder); ok {
			return "epic", "cache", rest
		}
		return "", "", ""
	}
	id, rest, ok := strings.Cut(name, "/")
	if !ok {
		return "", "", ""
	}
	if rest == "state.json" {
		return id, "state", ""
	}
	if rel, ok := strings.CutPrefix(rest, cacheFolder); ok {
		return id, "cache", rel
	}
	return "", "", ""
}

func (s *Service) restoreBackup(path, password string) (int, error) {
	invalid := errors.New("Ce fichier n’est pas une sauvegarde rriSwitcher valide.")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > maxBackupBytes {
		return 0, invalid
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, invalid
	}
	if backupcrypt.IsEncrypted(data) {
		if password == "" {
			return 0, errors.New("Cette sauvegarde est chiffrée : saisissez son mot de passe.")
		}
		if data, err = backupcrypt.Decrypt(data, password); err != nil {
			return 0, err
		}
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(reader.File) > maxBackupFiles {
		return 0, invalid
	}

	var manifestFile *zip.File
	for _, file := range reader.File {
		if file.Name == "manifest.json" {
			manifestFile = file
		}
	}
	if manifestFile == nil {
		return 0, invalid
	}
	raw, err := readZipEntry(manifestFile, 64<<10)
	var manifest backupManifest
	if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.Format != backupFormat || manifest.Version < 1 {
		return 0, invalid
	}
	if manifest.Version > backupVersion {
		return 0, errors.New("Cette sauvegarde vient d’une version plus récente de rriSwitcher.")
	}
	if manifest.Version == 1 && manifest.Launcher != epic {
		return 0, invalid
	}

	parts := map[string]*backupPart{}
	for _, launcher := range backupLaunchers {
		parts[launcher.id] = &backupPart{key: launcher.key, cache: launcher.cache}
	}
	var total uint64
	for _, file := range reader.File {
		if file.Name == "manifest.json" {
			continue
		}
		id, kind, rel := classifyEntry(file.Name, manifest.Version)
		part := parts[id]
		if part == nil || kind == "" {
			return 0, invalid
		}
		if kind == "state" {
			if part.state != nil {
				return 0, invalid
			}
			part.state = file
			continue
		}
		rel = strings.TrimSuffix(rel, "/")
		if !part.cache {
			return 0, invalid
		}
		if rel == "" {
			continue
		}
		if !fs.ValidPath(rel) || strings.ContainsAny(rel, `\:`) {
			return 0, invalid
		}
		if file.FileInfo().IsDir() {
			continue
		}
		if !file.Mode().IsRegular() {
			return 0, invalid
		}
		if total += file.UncompressedSize64; total > maxBackupBytes {
			return 0, invalid
		}
		part.files = append(part.files, file)
		part.names = append(part.names, rel)
	}
	var restored []*backupPart
	for _, launcher := range backupLaunchers {
		part := parts[launcher.id]
		if part.state == nil && len(part.files) == 0 {
			continue
		}
		if part.state == nil || part.cache && !slices.Contains(part.names, "ids.json") {
			return 0, invalid
		}
		restored = append(restored, part)
	}
	if len(restored) == 0 {
		return 0, invalid
	}
	states := map[string]platform.RelaisBackupState{}
	for _, part := range restored {
		raw, err := readZipEntry(part.state, maxBackupConfig)
		var state platform.RelaisBackupState
		if err != nil || json.Unmarshal(raw, &state) != nil {
			return 0, invalid
		}
		states[part.key] = state
	}

	// Keep a copy of the current state so that a restore can always be undone.
	if root, err := paths.DataRoot(); err == nil {
		folder := filepath.Join(root, "Backups")
		safety := filepath.Join(folder, safetyPrefix+time.Now().Format("2006-01-02_15-04-05")+backupExt)
		switch err := s.writeBackup(safety, ""); {
		case err == nil:
			backupkeep.Prune(folder, safetyPrefix, backupExt, safetyKeep)
		case !errors.Is(err, errNoAccounts):
			return 0, fmt.Errorf("Impossible de sauvegarder l’état actuel avant la restauration : %w", err)
		}
	}

	type swap struct {
		dir, old string
		had      bool
	}
	var swapped []swap
	rollback := func() {
		for i := len(swapped) - 1; i >= 0; i-- {
			_ = os.RemoveAll(swapped[i].dir)
			if swapped[i].had {
				_ = os.Rename(swapped[i].old, swapped[i].dir)
			}
		}
	}
	for _, part := range restored {
		if !part.cache {
			continue
		}
		dir, err := paths.LoginCacheDir(part.key)
		if err != nil {
			rollback()
			return 0, err
		}
		stage, old := dir+".import", dir+".old"
		_ = os.RemoveAll(stage)
		_ = os.RemoveAll(old)
		if err := extractCache(part.files, part.names, stage); err != nil {
			_ = os.RemoveAll(stage)
			rollback()
			return 0, err
		}
		current := swap{dir: dir, old: old, had: true}
		if err := os.Rename(dir, old); err != nil {
			if !errors.Is(err, os.ErrNotExist) {
				_ = os.RemoveAll(stage)
				rollback()
				return 0, err
			}
			current.had = false
		}
		swapped = append(swapped, current)
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			_ = os.RemoveAll(stage)
			rollback()
			return 0, err
		}
		if err := os.Rename(stage, dir); err != nil {
			_ = os.RemoveAll(stage)
			rollback()
			return 0, err
		}
	}
	known := map[string][]basic.AccountListItemDTO{}
	count := 0
	for _, part := range restored {
		if !part.cache {
			continue
		}
		accounts, err := s.core.GetAccountsList(part.key)
		if err != nil {
			rollback()
			return 0, invalid
		}
		known[part.key] = accounts
		count += len(accounts)
	}
	for _, item := range swapped {
		_ = os.RemoveAll(item.old)
	}

	var firstErr error
	prefsApplied := false
	for _, part := range restored {
		accounts, ok := known[part.key]
		if !ok { // Steam: the accounts belong to its client
			if rows, err := s.launcherRows(part.key); err == nil {
				for _, row := range rows {
					accounts = append(accounts, basic.AccountListItemDTO{UniqueID: row.ID})
				}
			}
		}
		clean := sanitizeState(states[part.key], accounts)
		if err := s.platform.ImportRelaisState(part.key, clean); err != nil && firstErr == nil {
			firstErr = err
		}
		if !prefsApplied && clean.Preferences.View != nil {
			s.applyTrayPreference(clean.Preferences)
			prefsApplied = true
		}
	}
	if firstErr != nil {
		return count, fmt.Errorf("Comptes restaurés, mais les réglages n’ont pas pu être appliqués : %w", firstErr)
	}
	return count, nil
}

// extractCache writes files into stage; names[i] is the path of files[i] relative to the cache folder.
func extractCache(files []*zip.File, names []string, stage string) error {
	if err := os.MkdirAll(stage, 0o755); err != nil {
		return err
	}
	var written int64
	for i, file := range files {
		rel := names[i]
		target := filepath.Join(stage, filepath.FromSlash(rel))
		if !strings.HasPrefix(target, stage+string(os.PathSeparator)) {
			return errors.New("Ce fichier n’est pas une sauvegarde rriSwitcher valide.")
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		rc, err := file.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			rc.Close()
			return err
		}
		n, err := io.Copy(out, io.LimitReader(rc, int64(file.UncompressedSize64)+1))
		rc.Close()
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if written += n; err != nil || n > int64(file.UncompressedSize64) || written > maxBackupBytes {
			return errors.New("Ce fichier n’est pas une sauvegarde rriSwitcher valide.")
		}
	}
	return nil
}

// sanitizeState keeps only values the interface itself could have produced, for accounts that exist.
func sanitizeState(state platform.RelaisBackupState, accounts []basic.AccountListItemDTO) platform.RelaisBackupState {
	known := make(map[string]bool, len(accounts))
	for _, a := range accounts {
		known[a.UniqueID] = true
	}
	clean := platform.RelaisBackupState{Appearance: map[string]platform.AccountAppearance{}, Notes: map[string]string{}}
	if p := state.Preferences; p.View != nil &&
		(p.Theme == "light" || p.Theme == "dark" || p.Theme == "system" || p.Theme == "oled") &&
		i18n.SupportsLanguage(p.Language) && (p.Size == "small" || p.Size == "normal" || p.Size == "large") {
		clean.Preferences = p
		if p.View.Sort != "alpha" && p.View.Sort != "recent" && p.View.Sort != "custom" {
			clean.Preferences.View.Sort = ""
		}
		if p.View.AutoLockMinutes < 0 || p.View.AutoLockMinutes > maxAutoLockMinutes {
			clean.Preferences.View.AutoLockMinutes = 0
		}
	}
	for id, value := range state.Appearance {
		if known[id] && validateAppearance(&value) == nil {
			clean.Appearance[id] = value
		}
	}
	for id, note := range state.Notes {
		if note = strings.TrimSpace(note); known[id] && note != "" && len([]rune(note)) <= maxNoteRunes {
			clean.Notes[id] = note
		}
	}
	return clean
}
