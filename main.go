package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/shaoao/timbre/bridge"
	"github.com/shaoao/timbre/internal/api"
	"github.com/shaoao/timbre/internal/app"
	"github.com/shaoao/timbre/internal/player"
)

func main() {
	backend := bridge.NewApp()
	backend.Start()

	client := api.NewClient()
	music := player.New()
	state := app.NewState(client, backend, music)

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:                "Timbre",
			Width:                1280,
			Height:               820,
			MinWidth:             980,
			MinHeight:            640,
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 12, Y: 12},
			Vibrancy:             mygo.VibrancySidebar,
			BackgroundColor:      "light-dark(#f8f8f8, #0b0b0b)",
			Content:              ui.View(state.Root),
		})
		// The web-login fallback keeps its own session so its cookies never
		// mix with the app's web views, and stays signed in between runs.
		session := mygo.NewSession("xiaoyuzhou-web")
		state.SetWebLoginFactory(session, func(sess *mygo.Session) (*mygo.WebView, error) {
			return win.NewWebView(mygo.WebViewOptions{
				URL:             "https://accounts.xiaoyuzhoufm.com/",
				Page:            mygo.PageOptions{Session: sess},
				BackgroundColor: "light-dark(#ffffff, #111111)",
			})
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	backend.Shutdown()
}
