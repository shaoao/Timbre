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
		mygo.NewWindow(mygo.WindowOptions{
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
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	backend.Shutdown()
}
