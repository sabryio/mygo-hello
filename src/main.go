// Hello, MyGo is a native MyGo window: the whole interface is drawn by
// MyGo from Go, with no HTML and no webview.
//
// This file is the composition root and nothing else: it picks the clock the
// app reads, hands the use cases to the window's adapter, and opens the
// window. The rules live in package greeting, the use cases in package hello,
// the drawing in package native, and the dependency arrow points one way:
//
//	greeting  <-  hello  <-  native  <-  main
//	   (no imports)          (the toolkit)
package main

import (
	"log"
	"time"
	_ "time/tzdata" // the clock reads Cairo's hour on any machine

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"hello-mygo/hello"
	"hello-mygo/native"
)

// The window's size and the smallest it may be dragged.
const (
	winW, winH = 1120, 760
)

func main() {
	// The app shows Cairo's hour whatever the machine's own zone is.
	loc, err := time.LoadLocation("Africa/Cairo")
	if err != nil {
		loc = time.Local
	}

	app := native.New(hello.New(hello.InZone(loc)))

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Hello, MyGo",
			Width:     winW,
			Height:    winH,
			MinWidth:  760,
			MinHeight: 560,
			StateKey:  "main",
			Content:   ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
