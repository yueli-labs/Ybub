package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

// createSingleInstanceOptions 创建单实例选项
func createSingleInstanceOptions(showWindow func()) *application.SingleInstanceOptions {
	return &application.SingleInstanceOptions{
		UniqueID: "com.ybub.yueli",
		OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
			showWindow()
		},
	}
}
