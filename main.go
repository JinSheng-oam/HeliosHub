package main

import (
	"embed"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	appservice "github.com/JinSheng-oam/HeliosHub/internal/app"
	"github.com/JinSheng-oam/HeliosHub/internal/desktop"
	"github.com/JinSheng-oam/HeliosHub/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var appIcon []byte

func acquireSingleInstance() bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createMutex := kernel32.NewProc("CreateMutexW")
	name, err := syscall.UTF16PtrFromString(`Local\HeliosHub_SingleInstance`)
	if err != nil {
		return true
	}
	h, _, lastErr := createMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return true
	}
	// ERROR_ALREADY_EXISTS = 183
	return lastErr != syscall.Errno(183)
}

func parseLaunchGameFlag(args []string) string {
	for i := 1; i < len(args); i++ {
		a := strings.TrimSpace(args[i])
		if a == "--launch-game" && i+1 < len(args) {
			return strings.TrimSpace(args[i+1])
		}
		if strings.HasPrefix(a, "--launch-game=") {
			return strings.TrimSpace(strings.TrimPrefix(a, "--launch-game="))
		}
	}
	return ""
}

func main() {
	launchGameID := parseLaunchGameFlag(os.Args)
	if !acquireSingleInstance() {
		if launchGameID != "" {
			_ = desktop.WriteLaunchTrigger(launchGameID)
		}
		return
	}
	dbPath, err := store.DefaultDBPath()
	if err != nil {
		log.Fatalf("resolve db path: %v", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	svc := appservice.NewHeliosService(st)
	if launchGameID != "" {
		svc.SetPendingLaunchGame(launchGameID)
	}

	app := application.New(application.Options{
		Name:        "HeliosHub",
		Description: "Lightweight Windows game launcher focused on automated HDR, refresh rate, and power plan switching.",
		Services: []application.Service{
			application.NewService(svc),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: localCoverMiddleware,
		},
	})

	svc.SetApp(app)

	initialBackdrop := application.Acrylic
	if cfg, err := st.GetSettings(); err == nil {
		if !cfg.DesktopBackdrop {
			initialBackdrop = application.None
		} else if cfg.BackdropStyle == "mica" {
			initialBackdrop = application.Mica
		}
	}

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "HeliosHub",
		Width:            1280,
		Height:           720,
		MinWidth:         1024,
		MinHeight:        640,
		Frameless:        true,
		BackgroundType:   application.BackgroundTypeTranslucent,
		BackgroundColour: application.NewRGBA(255, 255, 255, 0),
		Windows: application.WindowsWindow{
			BackdropType: initialBackdrop,
			Theme:        application.Light,
		},
		URL: "/",
	})
	svc.SetWindow(mainWindow)

	showMainWindow := func() {
		if mainWindow.IsMinimised() {
			mainWindow.Restore()
		}
		mainWindow.Show()
		mainWindow.Focus()
	}

	// System tray icon & menu
	tray := app.SystemTray.New()
	tray.SetTooltip("HeliosHub")
	tray.SetIcon(appIcon)
	tray.OnClick(showMainWindow)
	tray.OnDoubleClick(showMainWindow)
	menu := app.NewMenu()
	menu.Add("打开 HeliosHub").OnClick(func(ctx *application.Context) {
		showMainWindow()
	})
	hdrItem := menu.Add("切换 HDR")
	hdrItem.OnClick(func(ctx *application.Context) {
		_, _ = svc.TogglePrimaryHDR()
	})
	svc.SetTrayHDRItem(hdrItem)
	menu.Add("恢复显示状态").OnClick(func(ctx *application.Context) {
		_ = svc.RestoreSystemState()
	})
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(ctx *application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)

	mainWindow.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		settings, err := svc.GetSettings()
		if err != nil {
			return
		}
		switch settings.CloseAction {
		case "tray":
			mainWindow.Hide()
			e.Cancel()
		case "exit":
			return
		default: // "ask" (first time or user chose to be asked every time)
			e.Cancel()
			showMainWindow()
			app.Event.Emit("app:confirm_close", nil)
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

func localCoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/local-cover" {
			next.ServeHTTP(w, r)
			return
		}
		raw := strings.TrimSpace(r.URL.Query().Get("path"))
		if raw == "" {
			http.Error(w, "missing path", http.StatusBadRequest)
			return
		}
		clean := filepath.Clean(raw)
		if !filepath.IsAbs(clean) || strings.Contains(raw, "..") {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		ext := strings.ToLower(filepath.Ext(clean))
		var contentType string
		switch ext {
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		case ".webp":
			contentType = "image/webp"
		default:
			http.Error(w, "unsupported image type", http.StatusForbidden)
			return
		}
		data, err := os.ReadFile(clean)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data)
	})
}
