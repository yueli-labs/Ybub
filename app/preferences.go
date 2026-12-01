package app

import (
	"errors"
	"sync"
	"ybub/internal/uilang"

	"github.com/wailsapp/wails/v3/pkg/application"
	"ybub/services/conf"
)

// SetMenuLanguage refreshes custom native menus and the language for subsequent dialogs.
func (p *Preferences) SetMenuLanguage(locale string) error {
	if locale != "zh-CN" && locale != "en" {
		return errors.New("unsupported UI language")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	application.InvokeSync(func() {
		uilang.SetEnglish(locale == "en")
		p.desktop.setupApplicationMenu()
		if p.desktop.systray != nil {
			p.desktop.createTrayMenu()
		}
	})
	return nil
}

// Preferences is bound to the local desktop window.
type Preferences struct {
	desktop *App
	mu      sync.Mutex
}

func (p *Preferences) WindowPreferences() conf.WindowPreferences {
	return p.desktop.config.WindowPreferences()
}

func (p *Preferences) SetWindowPreferences(next conf.WindowPreferences) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	a := p.desktop
	prev := a.config.WindowPreferences()
	if next == prev {
		return nil
	}
	if err := a.config.SetWindowPreferences(next); err != nil {
		return err
	}
	if prev.AlwaysOnTop != next.AlwaysOnTop {
		a.mainWindow.SetAlwaysOnTop(next.AlwaysOnTop)
	}
	if prev.TrayVisible != next.TrayVisible {
		application.InvokeSync(func() {
			if next.TrayVisible {
				a.setupSystemTray(a.icons)
			} else if a.systray != nil {
				a.systray.Destroy()
				a.systray = nil
			}
		})
	}
	return nil
}

func (p *Preferences) LoginEnabled() (bool, error) {
	return p.desktop.app.Autostart.IsEnabled()
}

func (p *Preferences) SetLoginEnabled(enabled bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	manager := p.desktop.app.Autostart
	var err error
	if enabled {
		err = manager.Enable()
	} else {
		err = manager.Disable()
	}
	if err != nil {
		return err
	}
	actual, err := manager.IsEnabled()
	if err == nil && actual != enabled {
		return errors.New("登录自启尚未生效，请检查系统的登录启动项")
	}
	return err
}
