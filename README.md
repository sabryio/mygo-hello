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
