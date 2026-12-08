package platform

import "strings"

var engineLocales = map[string]string{"fr": "fr-FR", "en": "en-US", "de": "de-DE", "es": "es-ES", "pt": "pt-BR", "zh": "zh-CN", "ja": "ja-JP", "ko": "ko-KR", "ru": "ru-RU"}

// Relais-only view state lives alongside the engine's common preferences.
type RelaisView struct {
	TrayDisabled bool           `json:"trayDisabled,omitempty"`
	EpicOrder    []string       `json:"epicOrder,omitempty"`
	ClassicEpic  bool           `json:"classicEpic,omitempty"`
	LastPlatform string         `json:"lastPlatform,omitempty"`
	TutorialDone *bool          `json:"tutorialDone"`
	ReduceMotion bool           `json:"reduceMotion,omitempty"`
	Expanded     bool           `json:"expanded"`
	Platforms    []string       `json:"platforms"`
	ReadNotes    string         `json:"readNotes"`
	Avatars      map[string]int `json:"avatars"`
	Sort         string         `json:"sort,omitempty"`
	// NoUpdateCheck turns off the check for a newer release at startup.
	NoUpdateCheck bool `json:"noUpdateCheck,omitempty"`
	// AutoBackup writes a weekly backup into the data folder and keeps the last few.
	AutoBackup bool `json:"autoBackup,omitempty"`
	// ConfirmSwitch asks for confirmation before changing session.
	ConfirmSwitch bool `json:"confirmSwitch,omitempty"`
	// AutoLockMinutes locks the app after this many idle minutes (0 = never).
	AutoLockMinutes int `json:"autoLockMinutes,omitempty"`
}
type RelaisPreferences struct {
	Theme    string      `json:"theme"`
	Language string      `json:"language"`
	Size     string      `json:"size"`
	View     *RelaisView `json:"view,omitempty"`
}

func (p *PlatformService) RelaisPreferences() (prefs RelaisPreferences, err error) {
	err = p.withSettingsRead(func(s *AppSettings) error {
		if s.RelaisView == nil {
			return nil
		} // A previous release may still need importing.
		prefs.Theme = s.Theme
		prefs.Language, _, _ = strings.Cut(strings.ToLower(s.Language), "-")
		if engineLocales[prefs.Language] == "" {
			prefs.Language = "en"
		}
		prefs.Size = "normal"
		if s.InterfaceScale > 1 {
			prefs.Size = "large"
		} else if s.InterfaceScale > 0 && s.InterfaceScale < 1 {
			prefs.Size = "small"
		}
		prefs.View = s.RelaisView
		return nil
	})
	return
}
func (p *PlatformService) SaveRelaisPreferences(prefs RelaisPreferences) error {
	return p.withSettingsWrite(func(s *AppSettings) error {
		s.Theme = prefs.Theme
		s.Language = engineLocales[prefs.Language]
		s.InterfaceScale = map[string]float64{"normal": 1, "small": 0.90, "large": 1.12}[prefs.Size]
		s.RelaisView = prefs.View
		return nil
	})
}

// Windows registration is handled by Relais under its own application ID.
func (p *PlatformService) RecordRelaisAutostart(enabled bool) error {
	return p.withSettingsWrite(func(s *AppSettings) error { s.StartTrayWithWindows = enabled; return nil })
}

// RelaisBackupState is the part of Relais' own settings that travels in a backup.
type RelaisBackupState struct {
	Preferences RelaisPreferences            `json:"preferences"`
	Appearance  map[string]AccountAppearance `json:"appearance"`
	Notes       map[string]string            `json:"notes"`
}

func (p *PlatformService) ExportRelaisState(launcher string) (RelaisBackupState, error) {
	state := RelaisBackupState{Appearance: map[string]AccountAppearance{}, Notes: map[string]string{}}
	prefs, err := p.RelaisPreferences()
	if err != nil {
		return state, err
	}
	state.Preferences = prefs
	err = p.withSettingsRead(func(s *AppSettings) error {
		for id, value := range s.RelaisAppearance[launcher] {
			state.Appearance[id] = value
		}
		return nil
	})
	if err != nil {
		return state, err
	}
	ps, err := LoadPlatformSettings(launcher)
	if err != nil {
		return state, err
	}
	for id, note := range ps.AccountNotes {
		state.Notes[id] = note
	}
	return state, nil
}

// ImportRelaisState replaces the preferences, appearances and notes. The caller validates the values.
func (p *PlatformService) ImportRelaisState(launcher string, state RelaisBackupState) error {
	err := p.withSettingsWrite(func(s *AppSettings) error {
		if prefs := state.Preferences; prefs.View != nil {
			s.Theme = prefs.Theme
			s.Language = engineLocales[prefs.Language]
			s.InterfaceScale = map[string]float64{"normal": 1, "small": 0.90, "large": 1.12}[prefs.Size]
			s.RelaisView = prefs.View
		}
		if len(state.Appearance) == 0 {
			delete(s.RelaisAppearance, launcher)
			return nil
		}
		if s.RelaisAppearance == nil {
			s.RelaisAppearance = make(map[string]map[string]AccountAppearance)
		}
		s.RelaisAppearance[launcher] = state.Appearance
		return nil
	})
	if err != nil {
		return err
	}
	ps, err := LoadPlatformSettings(launcher)
	if err != nil {
		return err
	}
	ps.AccountNotes = state.Notes
	if ps.AccountNotes == nil {
		ps.AccountNotes = map[string]string{}
	}
	return SavePlatformSettings(launcher, ps)
}
