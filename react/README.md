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

## The thing React buys here: the layout mirrors

Choosing العربية sets `document.documentElement.dir = "rtl"` and the whole
window turns over: header, card, pills, chips, footer. One attribute, no second
stylesheet, and the native build cannot do this with a string.

![Arabic: the whole layout mirrored](../screenshots/react/4-arabic-rtl.png)

*العربية: the greeting in Arabic, and the entire layout mirrored right to left.
The headline, the clock, the chips and the footer keep `dir="ltr"`, or their
punctuation moves to the wrong end.*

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

![The window as it opens](../screenshots/react/1-hello-world.png)

*The window as it opens: the sky, the stars, the Cairo clock from Go's event,
and the facts Go reported at startup.*

<table>
  <tr>
    <td width="50%"><img src="../screenshots/react/3-confetti.png" alt="confetti after Say hello"></td>
    <td width="50%"><img src="../screenshots/react/5-resized.png" alt="resized to 880x600"></td>
  </tr>
  <tr>
    <td><i>Say hello: confetti on a canvas over the page, the toast, the count, and <code>Studio.sayHello</code> with its round trip in the footer.</i></td>
    <td><i>Resized to 880x600, still in Arabic: the mirroring holds.</i></td>
  </tr>
</table>

## What React adds over the native version

- Gradient text on the headline (`background-clip: text`).
- A frosted glass card over the sky (`backdrop-filter: blur(18px)`).
- Real RTL, as above.
- A canvas starfield and canvas confetti that keep animating while React
  renders, because neither is in React's tree.
- A live IPC meter in the footer: every call to Go is timed in JavaScript and
  the last one is shown with its round trip. That is what the
  `Studio.greet → 68.00 ms` line in the screenshots is.

## Run it

    ./setup-webkit.sh   # once, on a machine without GTK 4.14+ / WebKitGTK 6.0
    ./run.sh            # builds the frontend and the binary, runs it on a
                        # virtual display, saves screenshots/live.png

`run.sh` expects Bun, the Go toolchain and the prefix (`$SR`,
`/home/sandbox/sysroot` by default).

## Two things worth knowing

`mygo generate` cannot run before `dist/` exists, because the Go package
embeds it, so `run.sh` builds the frontend first.

The npm package `mygo-cli` is published to `1.0.0-beta.10` while
`mygo-runtime` is at `beta.13`, so this project uses the Go CLI
(`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13`) and gives
`mygo.config.ts` a local `defineConfig` helper instead of importing it.
