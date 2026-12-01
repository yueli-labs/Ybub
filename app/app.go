package app

import (
	"embed"
	"log/slog"
	"ybub/internal/agentbridge"
	"ybub/internal/diagnostics"
	"ybub/internal/tasks"
	"ybub/services/conf"
	"ybub/services/scheduler"
	"ybub/services/server"
	"ybub/services/workspace"

	"github.com/rs/zerolog/log"

	"github.com/rs/zerolog"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func init() { application.RegisterEvent[bool]("tasks:changed") }

type App struct {
	config     *conf.ConfigManager
	icons      embed.FS
	app        *application.App
	mainWindow *application.WebviewWindow
	systray    *application.SystemTray

	log zerolog.Logger
}

type Config struct {
	Name        string
	Description string
	ConfigPath  string
	Assets      embed.FS
	IconFS      embed.FS
}

func startupFailure(native *application.App, logger zerolog.Logger, err error, title, advice string) *App {
	native.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		dialog := native.Dialog.Error().SetTitle(title).SetMessage(err.Error() + "\n\n" + advice)
		dialog.AddButton("退出 / Quit").SetAsDefault().OnClick(native.Quit)
		dialog.Show()
	})
	return &App{app: native, log: logger}
}

func New(config Config) *App {
	wailsApp := application.New(application.Options{
		Name:         config.Name,
		Description:  config.Description,
		MarshalError: diagnostics.Marshal,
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
	logger, err := initLogger(config.ConfigPath)
	if err != nil {
		return startupFailure(wailsApp, zerolog.Nop(), err, "YBub 无法创建日志目录 / Cannot create log directory",
			"请检查本机配置目录的写入权限和剩余空间，然后重新打开 YBub。\nCheck free space and write access in the local settings directory, then reopen YBub.")
	}
	log.Info().Str("appName", config.Name).Str("configPath", config.ConfigPath).Msg("开始初始化应用")

	configService, err := conf.New(config.ConfigPath)
	if err != nil {
		logger.Error().Err(err).Msg("无法打开本地配置")
		return startupFailure(wailsApp, logger, err, "YBub 无法打开配置 / Cannot open settings",
			"请检查配置文件和系统凭据库，处理后重新打开 YBub。\nCheck the config file and system credential store, then reopen YBub.")
	}

	schedulerService := scheduler.New()
	jobs := tasks.New(func() { wailsApp.Event.Emit("tasks:changed", true) })
	desktop := workspace.New(configService, server.New(configService), schedulerService, jobs)
	wailsApp.RegisterService(application.NewService(desktop))
	wailsApp.RegisterService(application.NewService(agentbridge.NewHost(configService, desktop, jobs)))

	app := &App{
		app:    wailsApp,
		config: configService,
		icons:  config.IconFS,

		log: logger,
	}

	// 初始化各个组件
	log.Info().Msg("开始初始化应用组件")

	log.Debug().Msg("设置主窗口")
	app.setupMainWindow()
	app.setupApplicationMenu()

	log.Debug().Msg("设置系统托盘")
	if configService.WindowPreferences().TrayVisible {
		app.setupSystemTray(config.IconFS)
	}
	wailsApp.RegisterService(application.NewService(&Preferences{desktop: app}))

	log.Info().Msg("应用初始化完成")
	return app
}

func (a *App) Run() error {
	a.log.Info().Msg("开始运行应用")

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
