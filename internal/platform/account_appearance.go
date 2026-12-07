package platform

// AccountAppearance is separate from view preferences so simultaneous changes
// to the rail, theme, or language cannot replace an account's appearance.
type AccountAppearance struct {
	Portrait string `json:"portrait,omitempty"`
	Banner   string `json:"banner,omitempty"`
	Start    string `json:"start,omitempty"`
	End      string `json:"end,omitempty"`
}

func (p *PlatformService) AccountAppearances(launcher string) (map[string]AccountAppearance, error) {
	var result map[string]AccountAppearance
	err := p.withSettingsRead(func(settings *AppSettings) error {
		result = settings.RelaisAppearance[launcher]
		return nil
	})
	return result, err
}

func (p *PlatformService) SetAccountAppearance(launcher, id string, value AccountAppearance) error {
	return p.withSettingsWrite(func(settings *AppSettings) error {
		group := settings.RelaisAppearance[launcher]
		if value == (AccountAppearance{}) {
			delete(group, id)
			if len(group) == 0 {
				delete(settings.RelaisAppearance, launcher)
			}
			return nil
		}
		if settings.RelaisAppearance == nil {
			settings.RelaisAppearance = make(map[string]map[string]AccountAppearance)
		}
		if group == nil {
			group = make(map[string]AccountAppearance)
			settings.RelaisAppearance[launcher] = group
		}
		group[id] = value
		return nil
	})
}
