package app

import (
	"embed"
	"log"
	"runtime"
	"ybub/internal/uilang"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// 设置系统托盘
func (a *App) setupSystemTray(iconFS embed.FS) {
	iconPath := "build/appicon.png"
	if runtime.GOOS == "darwin" {
		iconPath = "build/darwin/tray.png"
	}
	iconBytes, err := iconFS.ReadFile(iconPath)
	if err != nil {
		log.Printf("Failed to read icon file: %v", err)
		return
	}

	systray := a.app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		systray.SetTemplateIcon(iconBytes)
		systray.SetLabel("YBub")
	} else {
		systray.SetIcon(iconBytes)
	}

	// 设置点击事件
	systray.OnClick(func() {
		if a.mainWindow != nil {
			a.showMainWindow()
		}
	})
	systray.OnRightClick(systray.ShowMenu)
	a.systray = systray

	// 创建托盘菜单
	a.createTrayMenu()
}

// 创建托盘菜单
func (a *App) createTrayMenu() {
	menu := application.NewMenu()

	// 退出菜单项
	exitItem := menu.Add(uilang.Text("退出", "Quit"))
	exitItem.SetTooltip(uilang.Text("关闭软件", "Quit YBub"))
	exitItem.OnClick(func(*application.Context) {
		a.app.Quit()
	})

	// 显示/隐藏菜单项
	showItem := menu.Add(uilang.Text("显示 YBub", "Show YBub"))
	showItem.SetTooltip(uilang.Text("显示主窗口", "Show main window"))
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
