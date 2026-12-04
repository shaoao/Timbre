package bridge

import (
	"context"
	"log"
	"os"
	goruntime "runtime"

	"github.com/ultrazg/xyz/service"
)

// App is the native Go backend of Timbre, rewritten from upstream reference code
// behaviour (business API service, config, proxy, upgrades, logs) while the
// UI is rendered natively by MyGo.
type App struct {
	cancel  context.CancelFunc
	logFile *os.File
}

var app *App

// EventHandler receives backend events that used to be Wails events.
var EventHandler func(name string, args ...any)

func NewApp() *App {
	app = &App{}
	return app
}

// Start boots the in-process xyz business API service on localhost:23020.
func (a *App) Start() {
	logFile, err := initLog()
	if err != nil {
		log.Printf("初始化日志失败: %v", err)
	}
	a.logFile = logFile

	go func() {
		if err := service.Start(); err != nil {
			log.Printf("启动 xyz 服务失败: %v", err)
		}
	}()

	log.Println("Start")
	log.Printf("%s %s %s", APP_VERSION, goruntime.GOOS, goruntime.GOARCH)

	go CleanupStaleBackups()
}

func (a *App) Shutdown() {
	log.Println("Shutdown")
	if a.logFile != nil {
		_ = a.logFile.Close()
	}
}

func emitEvent(name string, args ...any) {
	if EventHandler != nil {
		EventHandler(name, args...)
	}
}

func IsWindows() bool { return goruntime.GOOS == "windows" }
func IsMacOS() bool   { return goruntime.GOOS == "darwin" }

func (a *App) ShowStickerModal(options ShowStickerModalOptions) {
	emitEvent("ShowStickerModal", options)
}

func (a *App) ShowProfileModal(options ShowProfileModalOptions) {
	emitEvent("ShowProfileModal", options)
}

func (a *App) ShowSubscriptionModal(options ShowSubscriptionModalOptions) {
	emitEvent("ShowSubscriptionModal", options)
}

func (a *App) ShowPodcastDetailModal(options ShowPodcastDetailModalOptions) {
	emitEvent("ShowPodcastDetailModal", options)
}
