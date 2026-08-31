package app

import (
	"embed"
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// https://v3alpha.wails.io/learn/systray/

// 设置系统托盘
func (a *App) setupSystemTray(iconFS embed.FS) {
	iconBytes, err := iconFS.ReadFile("build/appicon.png")
	if err != nil {
		log.Printf("Failed to read icon file: %v", err)
		return
	}

	systray := a.app.SystemTray.New()
	// systray.SetLabel("YBub")
	systray.SetIcon(iconBytes)
	if runtime.GOOS == "darwin" {
		systray.SetLabel("YBub")
	}

	// 设置点击事件
	systray.OnClick(func() {
		if a.mainWindow != nil {
			a.showMainWindow()
		}
	})
	a.systray = systray

	// 创建托盘菜单
	a.createTrayMenu()
}

// 创建托盘菜单
func (a *App) createTrayMenu() {
	menu := application.NewMenu()

	// 退出菜单项
	exitItem := menu.Add("退出")
	exitItem.SetTooltip("关闭软件")
	exitItem.OnClick(func(*application.Context) {
		a.app.Quit()
	})

	// 显示/隐藏菜单项
	showItem := menu.Add("显示 YBub")
	showItem.SetTooltip("显示主窗口")
	showItem.OnClick(func(*application.Context) {
		if a.mainWindow != nil {
			a.showMainWindow()
		}
	})

	a.systray.SetMenu(menu)
}

// 更新托盘图标
func (a *App) UpdateTrayIcon(iconData []byte) {
	if a.systray != nil {
		a.systray.SetIcon(iconData)
	}
}

// 更新托盘标签
func (a *App) UpdateTrayLabel(label string) {
	if a.systray != nil {
		a.systray.SetLabel(label)
	}
}
