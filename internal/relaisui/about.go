package relaisui

import (
	"TcNo-Acc-Switcher/internal/fsutil"
	_ "embed"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const Version = "3.8.0"

// UpdateRepository is the GitHub repository ("proprietaire/depot") whose latest
// release carries rriSwitcher.exe. Leave it empty to turn automatic updates off.
const UpdateRepository = "rri999/rriSwitcher"

// DiscordContact is the public support username shown in About.
const DiscordContact = ""

const engineVersion = "4.0.9"

//go:embed sources.zip
var sources []byte

func (s *Service) Versions() map[string]string {
	return map[string]string{"relais": Version, "engine": engineVersion, "discord": DiscordContact}
}
func (s *Service) OpenEngineSources() error {
	return application.Get().Browser.OpenURL("https://github.com/TCNOco/TcNo-Acc-Switcher/tree/v" + engineVersion)
}
func (s *Service) ExportSources() error {
	path, err := application.Get().Dialog.SaveFile().SetFilename("rriSwitcher-"+Version+"-sources.zip").AddFilter("ZIP", "*.zip").PromptForSingleSelection()
	if err != nil || path == "" {
		return err
	}
	return fsutil.WriteFileAtomic(path, sources, 0600)
}
