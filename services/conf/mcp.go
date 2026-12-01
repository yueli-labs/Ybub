package conf

func (c *ConfigManager) MCPEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data.MCPEnabled
}

func (c *ConfigManager) SetMCPEnabled(enabled bool) error {
	return c.change(func(d *configData) error {
		d.MCPEnabled = enabled
		return nil
	})
}
