package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"runtime"
)

func (a *App) setupApplicationMenu() {
	if runtime.GOOS != "darwin" {
		return
	}
	menu := application.NewMenu()
	menu.AddRole(application.AppMenu)
	menu.AddRole(application.EditMenu)
	menu.AddRole(application.WindowMenu)
	menu.Add("显示 YBub").OnClick(func(*application.Context) { a.showMainWindow() })
	a.app.Menu.Set(menu)
}
