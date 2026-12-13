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

| | native (root) | react/ |
|---|---|---|
| interface | MyGo's own toolkit, `ui` + `style` | React 19 in WebKitGTK 6.0 |
| how the page reaches Go | it is Go: signals and direct calls | `mygo generate` writes `src/mygo.ts`, a typed client |
| runs on this machine | GTK 4.14+ (private prefix here) | GTK 4.14+ and WebKitGTK 6.0 (private prefix here) |
| binary | 19 MB, 14.5 MB stripped | 16 MB, frontend embedded |

## What it is

A native MyGo window, 1120x760: a gradient sky with three aurora glows and a
vignette painted once into a `ui.Canvas`, 150 stars breathing over it, an
88px headline, and under it a greeting that follows the hour in Cairo, the
name typed in the field and the language (English, العربية, Français, 日本語).
`Say hello` throws 170 pieces of confetti, each a path the painter fills, and
posts a toast. The clock is Cairo time, with tzdata embedded so it reads
Cairo's hour on any machine.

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

## Screenshots

`screenshots/native/`, captured from the running window on a virtual display:

- `0-hello-world.png` the window as it opens
- `1-hello-sabry.png` after typing a name
- `2-confetti.png` after Say hello: confetti, toast, the count
- `3-arabic.png` after choosing العربية
- `4-resized.png` resized to 880x600

## Performance

The first version repainted four full-window gradients every frame and ran at
8 frames a second. The sky is now painted once into a canvas and shown as an
image, with the stars and confetti drawn over it: 55-60 frames a second at
1120x760 on the CPU (GTK's cairo renderer, no GPU on this machine).

## The React version

[react/README.md](react/README.md) covers the webview build: what the typed
client is, where it comes from, and the WebKitGTK prefix it needs to run here.
