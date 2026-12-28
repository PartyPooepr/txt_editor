package main

import (
	"os"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

func main() {
	go func() {
		// create new window
		w := new(app.Window)

		// set default size of the window, it is resizable
		w.Option(app.Size(unit.Dp(400), unit.Dp(600)))

		// set title of the window
		w.Option(app.Title("Part-time Text Editor"))

		var ops op.Ops

		// startButton is a clickable button
		var startButton widget.Clickable

		// th defines the material design style
		th := material.NewTheme()

		//listen for event in the window
		for {
			// grab the event first
			evt := w.Event()

			// check type of event
			switch eventType := evt.(type) {
			// sent when app should re-render
			case app.FrameEvent:
				gtx := app.NewContext(&ops, eventType)

				btn := material.Button(th, &startButton, "Start")

				btn.Layout(gtx)

				eventType.Frame(gtx.Ops)

			// sent when app exits
			case app.DestroyEvent:
				os.Exit(0)
			}
		}
	}()
	app.Main()
}
