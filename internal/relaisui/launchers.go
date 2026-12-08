package relaisui

import (
	"TcNo-Acc-Switcher/internal/basic"
	"TcNo-Acc-Switcher/internal/flowerror"
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/profileimage"
	"TcNo-Acc-Switcher/internal/security"
	"TcNo-Acc-Switcher/internal/steam"
	"TcNo-Acc-Switcher/internal/switchprogress"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const classicEpic = "Epic Games (Legacy)"
const riot = "Riot Games"

// extraLaunchers are templated platforms enabled in addition to Steam / Epic / Riot.
var extraLaunchers = []string{
	"Battle.net",
	"EA app",
	"Ubisoft Connect",
	"GOG Galaxy",
}

func supported(key string) bool {
	switch key {
	case classicEpic, epic, riot, "Steam":
		return true
	}
	for _, k := range extraLaunchers {
		if k == key {
			return true
		}
	}
	return false
}
func (s *Service) steamRows() ([]Account, error) {
	root, err := steam.ClientRoot()
	if err != nil {
		return nil, err
	}
	users, err := steam.ParseLoginUsers(steam.LoginUsersPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	active := steam.ActiveSessionSteamID64(users)
	styles, err := s.platform.AccountAppearances("Steam")
	if err != nil {
		return nil, err
	}
	cache, _ := profileimage.NewSnapshot("Steam")
	settings, err := platform.LoadPlatformSettings("Steam")
	if err != nil {
		return nil, err
	}
	tags, err := basic.BuildAccountTagMap("Steam")
	if err != nil {
		return nil, err
	}
	order, err := steam.LoadOrder()
	if err != nil {
		return nil, err
	}
	users = steam.MergeOrder(order, users)
	hidden, err := s.platform.HiddenSteamAccounts()
	if err != nil {
		return nil, err
	}
	var rows []Account
	for _, u := range users {
		if _, removed := hidden[u.SteamID64]; removed {
			continue
		}
		name := u.PersonaName
		if name == "" {
			name = u.AccountName
		}
		last := ""
		if ts, err := strconv.ParseInt(u.Timestamp, 10, 64); err == nil && ts > 0 {
			last = time.Unix(ts, 0).UTC().Format(time.RFC3339)
		}
		a := Account{Platform: "Steam", ID: u.SteamID64, Name: name, Active: u.SteamID64 == active, Appearance: styles[u.SteamID64], Note: settings.AccountNotes[u.SteamID64], Tags: tags[u.SteamID64], LastUsed: last}
		if file, ok := cache.CachedFilePath(a.ID); ok {
			a.Image = "/avatars/" + url.PathEscape(filepath.Base(file)) + "?platform=Steam"
		}
		rows = append(rows, a)
	}
	return rows, nil
}
func (s *Service) LauncherAction(key, action, id, name string) (string, error) {
	if !supported(key) {
		return "", errors.New("Plateforme indisponible.")
	}
	var warning string
	err := s.exclusive(func() error {
		if action == "switch" {
			switchprogress.Begin()
			defer switchprogress.End()
		}
		if err := security.RequireUnlocked(); err != nil {
			return err
		}
		var path string
		var err error
		if key == "Steam" {
			var root string
			root, err = steam.ClientRoot()
			if err == nil {
				path = steam.SteamExePath(root)
			}
		} else {
			path, err = s.platform.ResolvePlatformExeFullPath(key)
		}
		if err != nil {
			return err
		}
		if st, e := os.Stat(path); e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("Lanceur %s introuvable. Ouvrez les réglages pour le localiser.", key)
		}
		s.warning = ""
		defer func() { warning = s.warning }()
		switch action {
		case "add":
			if key == "Steam" {
				return s.steam.SteamAddNew()
			}
			return s.core.AddNew(key)
		case "save":
			if key == "Steam" {
				return errors.New("Steam mémorise les comptes dans son client.")
			}
			name = strings.TrimSpace(name)
			if err := validateName(name); err != nil {
				return err
			}
			return s.core.SaveCurrent(key, name)
		case "switch", "repair":
			rows, err := s.launcherRows(key)
			if err != nil {
				return err
			}
			for _, a := range rows {
				if a.ID != id {
					continue
				}
				if action == "repair" && a.Broken && key != "Steam" {
					live, err := basic.CurrentLiveUniqueID(basic.FlowDeps{PS: s.platform}, key)
					if err != nil {
						return err
					}
					if live != id {
						return fmt.Errorf("Connectez d’abord le compte concerné dans %s.", key)
					}
					return s.core.SaveCurrent(key, a.Name)
				}
				if action == "switch" && !a.Broken {
					if key == "Steam" {
						return s.steam.SwapToSteamAccount(id, -1, nil)
					}
					return s.core.SwapToAccount(key, id, nil)
				}
			}
			return errors.New("Ce compte est indisponible.")
		}
		return errors.New("Action inconnue.")
	})
	return warning, flowerror.Explain(err)
}
func (s *Service) LocateLauncher(key string) error {
	filenames := map[string]string{
		"Steam":           "steam.exe",
		riot:              "RiotClientServices.exe",
		classicEpic:       "EpicGamesLauncher.exe",
		epic:              "EpicGamesLauncher.exe",
		"Battle.net":      "Battle.net.exe",
		"EA app":          "EADesktop.exe",
		"Ubisoft Connect": "upc.exe",
		"GOG Galaxy":      "GalaxyClient.exe",
	}
	expected, ok := filenames[key]
	if !ok {
		return errors.New("Plateforme indisponible.")
	}
	return s.exclusive(func() error {
		file, err := application.Get().Dialog.OpenFile().SetTitle(key).AddFilter(key, expected).PromptForSingleSelection()
		if err != nil || file == "" {
			return err
		}
		if !strings.EqualFold(filepath.Base(file), expected) {
			return fmt.Errorf("Sélectionnez %s.", expected)
		}
		if key == "Steam" {
			if err = steam.UpdateSettings(func(st *steam.Settings) error { st.FolderPath = filepath.Dir(file); return nil }); err != nil {
				return err
			}
		}
		return s.platform.SetPlatformExePath(key, file)
	})
}
