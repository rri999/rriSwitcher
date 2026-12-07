// rriSwitcher. Built from the GPL-3.0 TcNo v4.0.9 account-management packages.
package main

import (
	"TcNo-Acc-Switcher/internal/platform"
	"TcNo-Acc-Switcher/internal/relaisui"
	"TcNo-Acc-Switcher/internal/winutil"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"golang.org/x/sys/windows"
	"math"
	"net/http"
	"strings"
	"sync/atomic"

	"io/fs"
	"os"
	"path/filepath"
	"unsafe"
)

//go:embed ui
var assets embed.FS

//go:embed epic.json
var catalogue []byte

// preferredWindowSize picks a fixed size from the primary work area so the
// window stays comfortable across DPI and screen sizes without free resize.
func preferredWindowSize() (width, height int) {
	const designW, designH = 1050, 696
	var work windows.Rect
	const spiGetWorkArea = 0x0030
	user32 := windows.NewLazySystemDLL("user32.dll")
	if r, _, _ := user32.NewProc("SystemParametersInfoW").Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&work)), 0); r != 0 {
		availW := float64(work.Right - work.Left)
		availH := float64(work.Bottom - work.Top)
		if availW > 0 && availH > 0 {
			// Fit within ~88% of the work area while preserving aspect ratio.
			scale := math.Min(availW*0.88/designW, availH*0.88/designH)
			// Convert physical pixels to Wails logical units before capping the size.
			if dpi := user32.NewProc("GetDpiForSystem"); dpi.Find() == nil {
				if value, _, _ := dpi.Call(); value > 0 {
					scale *= 96 / float64(value)
				}
			}
			scale = math.Min(scale, 1.35)
			w := int(math.Round(designW * scale))
			h := int(math.Round(designH * scale))
			if w > 0 && h > 0 {
				return w, h
			}
		}
	}
	return designW, designH
}

func run() error {
	root, err := platform.ResolveExeDir()
	if err != nil {
		return err
	}
	site, err := fs.Sub(assets, "ui")
	if err != nil {
		return err
	}
	// An isolated data directory gets its own window. Keep the established
	// singleton ID for the normal profile, including during upgrades.
	instanceID := "fr.relais.epic.accounts"
	if standard, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0); err == nil {
		if cache, err := os.UserCacheDir(); err == nil && !strings.EqualFold(filepath.Clean(cache), filepath.Clean(standard)) {
			instanceID = fmt.Sprintf("%s.%x", instanceID, sha256.Sum256([]byte(strings.ToLower(filepath.Clean(root)))))
		}
	}
	service := relaisui.New(instanceID)
	var win *application.WebviewWindow
	ready := make(chan struct{})
	var trayEnabled atomic.Bool
	show := func() { win.UnMinimise(); win.Show(); win.Focus() }
	files := http.NewServeMux()
	files.HandleFunc("/avatars/", serveAvatar)
	files.Handle("/", application.AssetFileServerFS(site))
	icon, err := assets.ReadFile("ui/art/brand.png")
	if err != nil {
		return err
	}
	app := application.New(application.Options{
		Icon: icon, Name: "rriSwitcher", Description: "Gestion locale des comptes de jeu",
		Services: []application.Service{application.NewService(service)},
		Assets:   application.AssetOptions{Handler: files},
		SingleInstance: &application.SingleInstanceOptions{UniqueID: instanceID, OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
			go func() {
				<-ready
				if !startInTray(data.Args, trayEnabled.Load()) {
					show()
				}
			}()
		}},
		Windows: application.WindowsOptions{WebviewUserDataPath: filepath.Join(root, "Interface")},
	})
	// V2 can still use the exact same account store. Serialize access with
	// its WPF app and with the previous manager's native singleton.
	if filepath.Base(root) == "TcNo-4.0.9" {
		name, _ := windows.UTF16PtrFromString(`Local\Relais.Epic.TcNo`)
		handle, err := windows.CreateMutex(nil, false, name)
		if handle != 0 {
			defer windows.CloseHandle(handle)
		}
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			return errors.New("Une version de rriSwitcher est déjà ouverte.")
		}
		if err != nil {
			return err
		}
		release, active, err := winutil.TryAcquireSingleton()
		if err != nil {
			return err
		}
		if active {
			return errors.New("Fermez la fenêtre TcNo de l’ancienne version et son icône de notification pour reprendre ses comptes dans rriSwitcher.")
		}
		defer release()
	}
	platform.SetEmbeddedPlatformsJSON(catalogue)
	if err := platform.InitDataPaths(root); err != nil {
		return err
	}

	relaisui.ReconcileStartup(service)
	prefs, err := service.Preferences()
	if err != nil {
		return err
	}
	trayEnabled.Store(relaisui.TrayEnabled(prefs))
	service.StartAutoBackup()
	theme := relaisui.StartupTheme(prefs)
	background := application.NewRGB(22, 24, 26)
	if theme == application.Light {
		background = application.NewRGB(248, 248, 245)
	}
	winW, winH := preferredWindowSize()
	win = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "relais", Title: "rriSwitcher · Mes comptes", Width: winW, Height: winH, URL: "/",
		DisableResize: true, MaximiseButtonState: application.ButtonDisabled, FullscreenButtonState: application.ButtonDisabled,
		Frameless: true, Hidden: startInTray(os.Args[1:], trayEnabled.Load()),
		BackgroundType:   application.BackgroundTypeSolid,
		BackgroundColour: background,
		Windows:          application.WindowsWindow{Theme: theme},
	})
	// Keep the window alive only when a tray icon can reopen it.
	var quitting atomic.Bool
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if quitting.Load() || relaisui.Quitting.Load() {
			return
		}
		if service.Busy() {
			e.Cancel()
			return
		}
		if trayEnabled.Load() {
			e.Cancel()
			win.Hide()
		}
	})
	var tray *application.SystemTray
	createTray := func() *application.SystemTray {
		menu := application.NewMenu()
		open := menu.Add("Ouvrir rriSwitcher").OnClick(func(*application.Context) { show() })
		quit := menu.Add("Quitter").OnClick(func(*application.Context) {
			// Never interrupt a file transaction (switch, save, repair).
			if service.Busy() {
				return
			}
			quitting.Store(true)
			app.Quit()
		})

		iconTray := app.SystemTray.New()
		iconTray.SetIcon(icon).OnClick(show).OnDoubleClick(show)
		iconTray.SetTooltip("rriSwitcher")
		iconTray.SetMenu(menu)
		iconTray.OnRightClick(func() {
			openLabel, quitLabel := service.TrayLabels()
			open.SetLabel(openLabel)
			quit.SetLabel(quitLabel)
			iconTray.OpenMenu()
		})
		return iconTray
	}
	if trayEnabled.Load() {
		tray = createTray()
	}
	relaisui.ObserveTrayMode(service, func(enabled bool) {
		if trayEnabled.Load() == enabled {
			return
		}
		application.InvokeSync(func() {
			if trayEnabled.Swap(enabled) == enabled {
				return
			}
			if enabled {
				tray = createTray()
				return
			}
			if !win.IsVisible() {
				show()
			}
			tray.Destroy()
			tray = nil
		})
	})
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) { close(ready) })
	return app.Run()
}
func startInTray(args []string, enabled bool) bool { return enabled && trayRequested(args) }
func trayRequested(args []string) bool {
	for _, arg := range args {
		if strings.EqualFold(arg, "-tray") || strings.EqualFold(arg, "--tray") {
			return true
		}
	}
	return false
}
func main() {
	relaisui.PrepareStart(os.Args[1:])
	if err := run(); err != nil {
		msg, _ := windows.UTF16PtrFromString(err.Error())
		title, _ := windows.UTF16PtrFromString("rriSwitcher")
		windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
		os.Exit(1)
	}
}
