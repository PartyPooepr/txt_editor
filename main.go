package main

import (
	"gioui.org/app"
	"gioui.org/unit"
)

func main() {
	go func() {
		// create new window
		w := new(app.Window)

		// set default size of the window, it is resizable
		w.Option(app.Size(unit.Dp(400), unit.Dp(600)))

		// set title of the window
		w.Option(app.Title("Part-time Text Editor"))

		//listen for event in the window
		for {
			w.Event()
		}
	}()
	app.Main()
}
