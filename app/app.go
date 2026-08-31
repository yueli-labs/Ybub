package app

import (
	"embed"
	"log/slog"
	"ybub/services/conf"
	"ybub/services/emitter"
	"ybub/services/scheduler"
	"ybub/services/server"
	servicecenter "ybub/services/service_center"

	"github.com/rs/zerolog/log"

	"github.com/rs/zerolog"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	app        *application.App
	mainWindow *application.WebviewWindow
	systray    *application.SystemTray
	scheduler  *scheduler.SchedulerService
	log        zerolog.Logger
}

type Config struct {
	Name        string
	Description string
	ConfigPath  string
	Assets      embed.FS
	IconFS      embed.FS
}

func New(config Config) *App {
	logger, err := initLogger(config.ConfigPath)
	if err != nil {
		panic(err)
	}
	log.Info().
		Str("appName", config.Name).
		Str("description", config.Description).
		Str("configPath", config.ConfigPath).
		Msg("开始初始化应用")

	// 创建Wails应用
	log.Debug().Msg("创建Wails应用实例")
	wailsApp := application.New(application.Options{
		Name:        config.Name,
		Description: config.Description,
		// Services:    createServices(config.ConfigPath),
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(config.Assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		SingleInstance: createSingleInstanceOptions(func() {
			current := application.Get()
			if window, ok := current.Window.GetByName("main"); ok {
				window.Show()
				window.UnMinimise()
				window.Focus()
			}
		}),
		LogLevel: slog.LevelError,
	})
	log.Debug().Msg("Wails应用实例创建成功")

	configService, err := conf.New(config.ConfigPath)
	if err != nil {
		panic(err)
	}

	schedulerService := scheduler.New()
	emitterService := emitter.New(wailsApp)
	serverService := server.New(configService, emitterService)
	serviceCenter := servicecenter.New(configService, serverService, schedulerService)

	wailsApp.RegisterService(application.NewService(emitterService))
	wailsApp.RegisterService(application.NewService(configService))
	wailsApp.RegisterService(application.NewService(serverService))
	wailsApp.RegisterService(application.NewService(serviceCenter))

	for _, project := range configService.ListProjects() {
		if err := schedulerService.AddTask(project, serverService.BackupProjectData); err != nil {
			log.Error().Err(err).Str("project", project.ID).Msg("无法加载备份计划")
		}
	}
	schedulerService.Start()

	app := &App{
		app:       wailsApp,
		scheduler: schedulerService,
		log:       logger,
	}

	// 初始化各个组件
	log.Info().Msg("开始初始化应用组件")

	log.Debug().Msg("设置主窗口")
	app.setupMainWindow()
	app.setupApplicationMenu()

	log.Debug().Msg("设置系统托盘")
	app.setupSystemTray(config.IconFS)

	log.Debug().Msg("启动事件发射器")
	app.startEventEmitter()

	log.Info().Msg("应用初始化完成")
	return app
}

func (a *App) Run() error {
	a.log.Info().Msg("开始运行应用")
	defer a.scheduler.ServiceShutdown()

	err := a.app.Run()
	if err != nil {
		a.log.Error().Err(err).Msg("应用运行失败")
		return err
	}

	a.log.Info().Msg("应用运行成功")
	return nil
}

func (a *App) Quit() {
	a.log.Info().Msg("退出应用")
	a.app.Quit()
	a.log.Info().Msg("应用已退出")
}

func (a *App) GetApp() *application.App {
	a.log.Debug().Msg("获取Wails应用实例")
	return a.app
}

func (a *App) GetMainWindow() *application.WebviewWindow {
	a.log.Debug().Msg("获取主窗口实例")
	return a.mainWindow
}
