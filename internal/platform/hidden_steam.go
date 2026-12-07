package platform

func (p *PlatformService) HiddenSteamAccounts() (map[string]string, error) {
	var result map[string]string
	err := p.withSettingsRead(func(s *AppSettings) error { result = s.HiddenSteam; return nil })
	return result, err
}

func (p *PlatformService) SetSteamHidden(id, name string) error {
	return p.withSettingsWrite(func(s *AppSettings) error {
		if name == "" {
			delete(s.HiddenSteam, id)
			return nil
		}
		if s.HiddenSteam == nil {
			s.HiddenSteam = map[string]string{}
		}
		s.HiddenSteam[id] = name
		return nil
	})
}
