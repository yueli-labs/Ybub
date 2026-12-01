package main

import (
	"embed"
	"log"
	"os"
	"ybub/app"
	"ybub/internal/agentbridge"
	"ybub/services/conf"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png build/darwin/tray.png
var iconFS embed.FS

func main() {
	configPath, err := conf.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" {
		if err := agentbridge.Proxy(configPath); err != nil {
			log.Fatal(err)
		}
		return
	}
	// 配置应用
	config := app.Config{
		Name:        "ybub",
		Description: "Docker Manager",
		ConfigPath:  configPath,
		Assets:      assets,
		IconFS:      iconFS,
	}

	// 创建应用实例
	application := app.New(config)

	// 运行应用
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}

}
