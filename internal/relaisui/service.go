// rriSwitcher, GPL-3.0. User-initiated Epic Preview operations only.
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
	"github.com/wailsapp/wails/v3/pkg/application"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
)

const epic = "Epic Games"

type Account struct {
	Platform   string                     `json:"platform"`
	ID         string                     `json:"id"`
	Name       string                     `json:"name"`
	Active     bool                       `json:"active"`
	Broken     bool                       `json:"broken"`
	LastUsed   string                     `json:"lastUsed,omitempty"`
	Note       string                     `json:"note,omitempty"`
	Tags       []basic.AccountTagDTO      `json:"tags,omitempty"`
	Image      string                     `json:"image,omitempty"`
	Appearance platform.AccountAppearance `json:"appearance"`
}
type Service struct {
	trayChanged    func(bool)
	steam          *steam.SteamService
	startup        startupRegistration
	startupWarning string
	core           *basic.BasicService
	platform       *platform.PlatformService
	mu             sync.Mutex
	busy           atomic.Bool
	warning        string
	update         updateState
	autoBackupOnce sync.Once
}

func New(instanceID string) *Service {
	p := &platform.PlatformService{}
	s := &Service{steam: steam.NewSteamService(), core: basic.NewBasicService(p), platform: p, startup: startupEntry{`Software\Microsoft\Windows\CurrentVersion\Run`, instanceID}}
	basic.RegisterCredentialSessionBackups(s.core)
	basic.SetFlowWarningReporter(func(_, message string) { s.warning = message })
	return s
}

// Called by the native close hook, never interrupts a file transaction.
func (s *Service) Busy() bool                   { return s.busy.Load() }
func (s *Service) Locked() bool                 { return security.AppLocked() }
func (s *Service) Unlock(password string) error { return security.UnlockApp(password) }
func (s *Service) List() ([]Account, error) {
	return s.ListLauncher(epic)
}
func (s *Service) ListLauncher(key string) ([]Account, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := security.RequireUnlocked(); err != nil {
		return nil, err
	}
	if !supported(key) {
		return nil, errors.New("Plateforme indisponible.")
	}
	return s.launcherRows(key)
}
func (s *Service) launcherRows(key string) ([]Account, error) {
	if key == "Steam" {
		return s.steamRows()
	}
	list, err := s.core.GetAccountsList(key)
	if err != nil {
		return nil, err
	}
	appearances, err := s.platform.AccountAppearances(key)
	if err != nil {
		return nil, err
	}
	// Metadata is optional: a failure only hides the last use, the note and the tags.
	details := map[string]basic.AccountEnrichmentDTO{}
	if rows, err := s.core.GetAccountsEnrichment(key); err == nil {
		for _, row := range rows {
			details[row.UniqueID] = row
		}
	}
	out := make([]Account, 0, len(list))
	images, _ := profileimage.NewSnapshot(key)
	for _, a := range list {
		row := Account{Platform: key, Appearance: appearances[a.UniqueID], ID: a.UniqueID, Name: a.DisplayName, Active: a.CurrentSession, Broken: a.SavedDataBroken,
			LastUsed: details[a.UniqueID].LastUsed, Note: details[a.UniqueID].Note, Tags: details[a.UniqueID].Tags}
		if path, ok := images.CachedFilePath(a.UniqueID); ok {
			row.Image = "/avatars/" + url.PathEscape(filepath.Base(path))
			if key != epic {
				row.Image += "?platform=" + url.QueryEscape(key)
			}
		}
		out = append(out, row)
	}
	return out, nil
}
func (s *Service) SuggestName() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.core.SuggestedSaveAccountName(epic)
}

// Use the engine's existing avatar sources when the platform advertises one.
func (s *Service) RefreshAvatars() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := security.RequireUnlocked(); err != nil {
		return err
	}
	if supported, err := s.core.PlatformUsesRemoteProfileImages(epic); err == nil && supported {
		s.core.StartBasicProfileImageRefresh(epic)
	}
	if s.core.PlatformProfileImagesSavedPerAccount(epic) {
		return s.core.RefreshSavedBasicProfileImages(epic)
	}
	return nil
}
func (s *Service) change(fn func() error) (string, error) {
	if !s.busy.CompareAndSwap(false, true) {
		return "", errors.New("Une opération est déjà en cours.")
	}
	defer s.busy.Store(false)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.warning = ""
	exe, err := s.platform.ResolvePlatformExeFullPath(epic)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(exe); err != nil || !st.Mode().IsRegular() {
		return "", errors.New("Lanceur Epic introuvable. Ouvrez Réglages, puis sélectionnez l’exécutable de la Preview.")
	}
	err = fn()
	return s.warning, flowerror.Explain(err)
}
func (s *Service) Save(name string) (string, error) {
	name = strings.TrimSpace(name)
	if err := validateName(name); err != nil {
		return "", err
	}
	return s.change(func() error { return s.core.SaveCurrent(epic, name) })
}
func validateName(name string) error {
	if name == "" || strings.ContainsAny(name, "/\\:*?\"<>|") || len([]rune(name)) > 100 {
		return errors.New("Choisissez un nom de 1 à 100 caractères, sans caractère réservé aux noms de fichiers.")
	}
	return nil
}
func (s *Service) Add() (string, error) { return s.change(func() error { return s.core.AddNew(epic) }) }
func (s *Service) Switch(id string) (string, error) {
	return s.change(func() error {
		switchprogress.Begin()
		defer switchprogress.End()
		accounts, err := s.core.GetAccountsList(epic)
		if err != nil {
			return err
		}
		for _, a := range accounts {
			if a.UniqueID == id && !a.SavedDataBroken {
				return s.core.SwapToAccount(epic, id, nil)
			}
		}
		return errors.New("Ce compte est indisponible. Actualise la liste ou enregistre à nouveau sa session.")
	})
}
func (s *Service) Locate(language string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	title := "Localiser Epic Games Launcher Preview"
	if lang, err := s.Messages(language); err == nil && lang[title] != "" {
		title = lang[title]
	}
	path, err := application.Get().Dialog.OpenFile().SetTitle(title).AddFilter("Epic Games Launcher", "EpicGamesLauncher.exe").PromptForSingleSelection()
	if err != nil || path == "" {
		return err
	}
	if !strings.EqualFold(filepath.Base(path), "EpicGamesLauncher.exe") {
		return errors.New("Sélectionnez EpicGamesLauncher.exe.")
	}
	return s.platform.SetPlatformExePath(epic, path)
}

func (s *Service) Repair(id string) (string, error) {
	return s.change(func() error {
		accounts, err := s.core.GetAccountsList(epic)
		if err != nil {
			return err
		}
		for _, account := range accounts {
			if account.UniqueID != id || !account.SavedDataBroken {
				continue
			}
			live, err := basic.CurrentLiveUniqueID(basic.FlowDeps{PS: s.platform}, epic)
			if err != nil {
				return err
			}
			if live == "" || live != id {
				return errors.New("Ouvrez ce compte dans Epic avant de le reconnecter.")
			}
			return s.core.SaveCurrent(epic, account.DisplayName)
		}
		return errors.New("Ce compte ne figure plus parmi les sessions expirées.")
	})
}

func (s *Service) SwitchPhase() string { return switchprogress.Phase() }
func (s *Service) CancelSwitch() bool  { return switchprogress.Cancel() }
