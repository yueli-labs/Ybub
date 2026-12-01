package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"runtime"
)

func (a *App) setupMainWindow() {
	a.mainWindow = a.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "YBub",
		AlwaysOnTop: a.config.WindowPreferences().AlwaysOnTop,
		Width:       1366, Height: 820, MinWidth: 900, MinHeight: 640,
		URL:              "/",
		Frameless:        runtime.GOOS != "darwin",
		BackgroundColour: application.NewRGB(23, 24, 26),
		Mac: application.MacWindow{
			// The web toolbar marks its empty space as draggable; its navigation buttons need normal clicks.
			Backdrop: application.MacBackdropNormal,
			TitleBar: application.MacTitleBarHiddenInsetUnified,
		},
	})
	// Keep the window alive so background backups and tray/Dock restoration work.
	a.mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()
		if runtime.GOOS != "darwin" && !a.config.WindowPreferences().TrayVisible {
			a.mainWindow.Minimise()
			return
		}
		a.mainWindow.Hide()
	})
	if runtime.GOOS == "darwin" {
		a.app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) {
			a.showMainWindow()
		})
	}
	a.mainWindow.Center()
}

func (a *App) showMainWindow() {
	if a.mainWindow == nil {
		return
	}
	a.mainWindow.Show()
	a.mainWindow.UnMinimise()
	a.mainWindow.Focus()
}
