# Hello, MyGo

The same small app built twice with [MyGo](https://mygo.run), the Go desktop
framework, to compare its two interface kinds side by side:

- **this directory**: native UI, drawn by MyGo itself from Go. No HTML, no
  JavaScript, no webview.
- **[react/](react/)**: the same app as a React frontend in the OS webview,
  with the TypeScript client MyGo generates from the Go service.

Both show a night sky, a greeting that follows the hour in Cairo, the name
typed in the field and the language chosen, confetti, a toast and a live
Cairo clock. The greeting, the clock and the facts come from Go in both.

## Side by side

The same moment in both builds: the name typed, the greeting changed.

<table>
  <tr>
    <td width="50%"><img src="screenshots/native/1-hello-sabry.png" alt="native UI, the name typed"></td>
    <td width="50%"><img src="screenshots/react/2-hello-sabry.png" alt="React in the webview, the name typed"></td>
  </tr>
  <tr>
    <td><b>Native UI</b><br>MyGo's own toolkit, <code>ui</code> + <code>style</code>. It is Go: signals and direct calls, no page, no bridge.</td>
    <td><b>React in the webview</b><br>React 19 in WebKitGTK 6.0. The page reaches Go through <code>src/mygo.ts</code>, the typed client <code>mygo generate</code> writes.</td>
  </tr>
</table>

## What it is

A native MyGo window, 1120x760: a gradient sky with three aurora glows and a
vignette painted once into a `ui.Canvas`, 150 stars breathing over it, an
88px headline, and under it a greeting that follows the hour in Cairo, the
name typed in the field and the language (English, العربية, Français, 日本語).
`Say hello` throws 170 pieces of confetti, each a path the painter fills, and
posts a toast. The clock is Cairo time, with tzdata embedded so it reads
Cairo's hour on any machine.

![The window as it opens](screenshots/native/0-hello-world.png)

*The window as it opens: the sky, the stars, the greeting for the hour in Cairo.*

<table>
  <tr>
    <td width="50%"><img src="screenshots/native/2-confetti.png" alt="confetti after Say hello"></td>
    <td width="50%"><img src="screenshots/native/3-arabic.png" alt="the greeting in Arabic"></td>
  </tr>
  <tr>
    <td><i>Say hello: 170 pieces of confetti, the toast, and the count.</i></td>
    <td><i>العربية: the greeting written and shaped in Arabic.</i></td>
  </tr>
</table>

## Architecture

Four packages, one arrow. Nothing in the first two imports the toolkit or
knows that a window exists.

```
src/
  greeting/   the domain: which words greet someone, at an hour, in a language
  hello/      the use cases: greet, count a hello, report what it runs on
  native/     the adapter: the window, the sky, the confetti, the words on screen
  main.go     the composition root: pick the clock, wire the two, open the window
```

`greeting` imports only `strings` and `time`. `hello` imports `greeting` and
the standard library, and owns the count and the shape it hands out. `native`
imports both and the toolkit. `main` imports all three and decides that the
clock reads Africa/Cairo.

- **The seam that is real**: `hello.Clock`, one method. It is what lets a test
  drive the use cases at any hour without a window, and it is the only
  interface in the app. Everything else is a concrete type.
- **The boundary at the edge**: `hello.Greeting` and `hello.Facts` are defined
  by the application, not by the view. The native build has no IPC, so its
  edge is the adapter: the window formats `Greeting.At` itself and adds the
  framework's version, which the application does not know. The React build in
  [react/](react/) is the same shape crossing a wire instead, serialized by
  the typed client. Neither version's frontend dictates what a greeting is.
- **What is not here on purpose**: no repository or gateway package (there is
  no storage), no service interface over the use cases (nothing swaps them),
  no DTO mapper beyond the one function that shapes `Greeting`. A layer that
  would be a pass-through struct does not exist.

`go test ./...` proves the rule rather than describing it: `greeting` and
`hello` are listed with their whole dependency graph and the test fails if
`github.com/egoist/mygo` appears in it, while `native` must import it or
nothing draws. `hello`'s own test drives the use cases through a fixed clock
with no window at all; `native`'s runs the real view headless through MyGo's
tester, typing a name and clicking the button.

![After the refactor: the same window](screenshots/native/5-after-refactor.png)

*After the refactor. Same window, same layout, same words: the screenshots
above are from before it, this one from after, and a pixel comparison of the
two differs only where the clock, the stars and the confetti are random.*

## Versions

- MyGo `v1.0.0-beta.13` (`github.com/egoist/mygo`)
- Go `1.27.5`

## Run it

    go run .            # needs GTK 4.14 or later on Linux, nothing else
    go test ./...       # the view runs without a window: it types, clicks, checks

This machine's GTK is older than 4.14 (Ubuntu 22.04 ships 4.6), so the app
here runs against a GTK 4.14.2 fetched into a private prefix, through that
prefix's own loader, with no root and nothing installed system-wide:

    ./run.sh            # builds, starts Xvfb, runs the app, saves a screenshot

`run.sh` expects the prefix at `$SR` (`/home/sandbox/sysroot` by default) and
the Go toolchain on `PATH`; on a machine with GTK 4.14+ installed, `go run .`
is all it takes.

![Resized to 880x600](screenshots/native/4-resized.png)

*Resized to 880x600: the layout reflows and the sky is repainted at the new size.*

## Performance

The first version repainted four full-window gradients every frame and ran at
8 frames a second. The sky is now painted once into a canvas and shown as an
image, with the stars and confetti drawn over it: 55-60 frames a second at
1120x760 on the CPU (GTK's cairo renderer, no GPU on this machine).

## The React version

[react/README.md](react/README.md) covers the webview build: what the typed
client is, where it comes from, and the WebKitGTK prefix it needs to run here.
