package conf

type WindowPreferences struct {
	AlwaysOnTop bool `yaml:"alwaysOnTop" json:"alwaysOnTop"`
	TrayVisible bool `yaml:"trayVisible" json:"trayVisible"`
}

func (c *ConfigManager) WindowPreferences() WindowPreferences {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.Window
}

func (c *ConfigManager) SetWindowPreferences(prefs WindowPreferences) error {
	return c.change(func(d *configData) error {
		d.Window = prefs
		return nil
	})
}
