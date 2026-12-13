# Hello, React

The same app as the repository root, as a React 19 frontend in the OS webview
instead of native UI drawn from Go.

**It needs a WebKitGTK 6.0 that Ubuntu 22.04 does not have.** MyGo's web
frontend shows pages in the system webview: WKWebView on macOS, WebView2 on
Windows, and on Linux GTK 4.14+ with WebKitGTK 6.0. This machine has GTK 3 and
WebKitGTK 4.0, so the app runs against a private prefix built from Ubuntu
24.04's packages, started through that prefix's own loader, with no root and
nothing installed system-wide. `setup-webkit.sh` does that, and also the
exec-path patch WebKitGTK needs for its helper processes (it starts them by
absolute path, which cannot exist here without root). On a machine with
GTK 4.14+ and WebKitGTK 6.0 installed, `go run .` is enough and none of that
applies.

## Versions

- MyGo `v1.0.0-beta.13` (`github.com/egoist/mygo`), Go `1.27.5`
- React `19.3`, TypeScript `7`, Vite `8.4`, built with Bun `1.3.3`
- WebKitGTK `6.0` (2.44.4), loaded by MyGo at run time, no cgo

## The typed client, and where it comes from

`main.go` binds one service and one event:

```go
mygo.Bind(&Studio{})                       // Studio.greet, .sayHello, .facts
var Clock = mygo.NewEvent[Tick]("clock")   // pushed every second
```

`mygo generate` reads those Go types and writes `src/mygo.ts`: an interface
for every struct, and a checked function per method, so the page calls

```ts
const g: Greeting = await Studio.greet(name, lang);
events.clock.on((t: Tick) => setTick(t));
```

with no JSON written by hand and no cast on either side. The file is
generated, not edited: change the Go signature and TypeScript stops
compiling until the page follows. `run.sh` regenerates it on every build.

Go decides the words the page shows: the greeting for the hour in Cairo, in
the language chosen, and the direction to lay it out in.

The built page is embedded in the Go binary (`//go:embed all:dist` plus
`mygo.SetFrontend`), so the app ships as one file.

## What React adds over the native version

- Gradient text on the headline (`background-clip: text`).
- A frosted glass card over the sky (`backdrop-filter: blur(18px)`).
- Real RTL: `document.documentElement.dir = "rtl"` mirrors the header, the
  card, the pills, the chips and the footer from one attribute. Strings that
  are technical (the headline, the clock, the chips, the footer) carry
  `dir="ltr"` so their punctuation does not move.
- A canvas starfield and canvas confetti that keep animating while React
  renders, because neither is in React's tree.
- A live IPC meter in the footer: every call to Go is timed in JavaScript and
  the last one is shown with its round trip.

## Run it

    ./setup-webkit.sh   # once, on a machine without GTK 4.14+ / WebKitGTK 6.0
    ./run.sh            # builds the frontend and the binary, runs it on a
                        # virtual display, saves screenshots/live.png

`run.sh` expects Bun, the Go toolchain and the prefix (`$SR`,
`/home/sandbox/sysroot` by default).

## Screenshots

`screenshots/react/`, captured from the running window on a virtual display:

- `1-hello-world.png` the window as it opens
- `2-hello-sabry.png` after typing a name, with the IPC meter
- `3-confetti.png` after Say hello: confetti, toast, the count
- `4-arabic-rtl.png` after choosing العربية: the layout mirrored
- `5-resized.png` resized to 880x600

## Two things worth knowing

`mygo generate` cannot run before `dist/` exists, because the Go package
embeds it, so `run.sh` builds the frontend first.

The npm package `mygo-cli` is published to `1.0.0-beta.10` while
`mygo-runtime` is at `beta.13`, so this project uses the Go CLI
(`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13`) and gives
`mygo.config.ts` a local `defineConfig` helper instead of importing it.
