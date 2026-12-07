package relaisui

import (
	"runtime"
	"strings"

	"TcNo-Acc-Switcher/internal/logsanitize"
)

// SupportLog returns the recent action log with account names and identifiers replaced by
// aliases, ready to paste into a support request.
func (s *Service) SupportLog() string {
	var b strings.Builder
	b.WriteString("rriSwitcher " + Version + " · moteur " + engineVersion + " · " + runtime.GOOS + "/" + runtime.GOARCH + "\n\n")
	if log := logsanitize.ActionLogForUpload(); log != "" {
		b.WriteString(log)
	} else {
		b.WriteString("(journal vide)")
	}
	return b.String()
}
