package relaisui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"TcNo-Acc-Switcher/internal/updater"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

const updateWaitFlag = "-update-wait"

// PrepareStart runs before anything else at launch. After an update the new
// process waits for the previous one to exit (it owns the single-instance lock),
// then removes the leftovers of the previous version.
func PrepareStart(args []string) {
	for i, arg := range args {
		value := ""
		switch {
		case strings.EqualFold(arg, updateWaitFlag) && i+1 < len(args):
			value = args[i+1]
		case strings.HasPrefix(strings.ToLower(arg), updateWaitFlag+"="):
			value = arg[len(updateWaitFlag)+1:]
		}
		if pid, err := strconv.ParseUint(value, 10, 32); err == nil && pid > 0 {
			waitForExit(uint32(pid))
		}
	}
	if exe, err := currentExecutable(); err == nil {
		updater.Cleanup(exe)
	}
}

func waitForExit(pid uint32) {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return
	}
	defer windows.CloseHandle(handle)
	_, _ = windows.WaitForSingleObject(handle, 20000)
}

// ApplyUpdate swaps in the downloaded rriSwitcher.exe, starts it and ends this process.
func (s *Service) ApplyUpdate() error {
	if !s.busy.CompareAndSwap(false, true) {
		return errors.New("Une opération est déjà en cours.")
	}
	fail := func(err error) error { s.busy.Store(false); return err }
	s.update.mu.Lock()
	staged := s.update.staged
	s.update.mu.Unlock()
	if _, err := os.Stat(staged); staged == "" || err != nil {
		return fail(errors.New("La mise à jour n’est pas téléchargée."))
	}
	target, err := currentExecutable()
	if err != nil {
		return fail(err)
	}
	if err := updater.Install(staged, target); err != nil {
		return fail(err)
	}
	cmd := exec.Command(target, updateWaitFlag, strconv.Itoa(os.Getpid()))
	cmd.Dir = filepath.Dir(target)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		updater.Rollback(target)
		return fail(errors.New("Impossible de redémarrer rriSwitcher. L’ancienne version a été conservée."))
	}
	_ = cmd.Process.Release()
	Quitting.Store(true)
	time.AfterFunc(400*time.Millisecond, func() { application.Get().Quit() })
	return nil
}
