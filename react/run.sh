#!/bin/bash
# Builds Hello, React and runs it on a virtual display, then screenshots it.
#
# The webview is WebKitGTK 6.0 out of a private prefix (see setup-webkit.sh):
# the machine has GTK 3, and the app needs GTK 4.14+ and WebKitGTK 6.0. The
# binary is a PIE so it can run through that prefix's own loader, which gives
# it that prefix's glibc as well.
#
# usage: ./run.sh [out.png]
set -u
here=$(cd "$(dirname "$0")" && pwd)
out=${1:-$here/screens/live.png}
SR=${SR:-/home/sandbox/sysroot}
LD=$SR/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2
export PATH=/home/sandbox/bun/bun-linux-x64:/home/sandbox/toolchain/go/bin:$PATH
export GOPATH=${GOPATH:-/home/sandbox/go} GOMODCACHE=${GOMODCACHE:-/home/sandbox/go/pkg/mod}

cd "$here/src" || exit 1
[ -d node_modules ] || bun install || exit 1
# The frontend first: the Go binary embeds dist, so `go` cannot even build
# the package (which `mygo generate` does) before dist exists.
bun run build:web || exit 1
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13 generate || exit 1
go build -buildmode=pie -o "$here/hello-react" . || exit 1

mkdir -p /tmp/xdgrun /tmp/xdgconfig /tmp/xdgcache
chmod 700 /tmp/xdgrun
export DISPLAY=:99 GDK_BACKEND=x11 XDG_DATA_DIRS=$SR/usr/share:/usr/share
export XDG_RUNTIME_DIR=/tmp/xdgrun XDG_CONFIG_HOME=/tmp/xdgconfig XDG_CACHE_HOME=/tmp/xdgcache
export WEBKIT_DISABLE_SANDBOX_THIS_IS_DANGEROUS=1 WEBKIT_DISABLE_COMPOSITING_MODE=1
export LIBGL_ALWAYS_SOFTWARE=1 GSK_RENDERER=cairo
export LIBGL_DRIVERS_PATH=$SR/usr/lib/x86_64-linux-gnu/dri
export GDK_DEBUG=gl-disable,vulkan-disable

rm -f /tmp/.X99-lock
Xvfb :99 -screen 0 1400x900x24 -nolisten tcp >/tmp/xvfb.log 2>&1 &
XPID=$!
sleep 2
# The patched WebKitGTK comes first: it is the same library with its helper
# process path pointing at a directory this script can write (setup-webkit.sh).
"$LD" --library-path "/home/sandbox/wkpatch:$SR/usr/lib/x86_64-linux-gnu" "$here/hello-react" >/tmp/app-react.log 2>&1 &
APP=$!
sleep 14
WID=$(xdotool search --name "Hello, React" | head -1)
if [ -z "$WID" ]; then echo "no window: see /tmp/app-react.log"; tail -20 /tmp/app-react.log; kill $XPID; exit 1; fi
eval $(xdotool getwindowgeometry --shell "$WID")
scrot -o /tmp/grab.png && magick /tmp/grab.png -crop "${WIDTH}x${HEIGHT}+${X}+${Y}" +repage "png:$out"
echo "screenshot: $out"
kill $APP 2>/dev/null; sleep 0.5; kill -9 $APP 2>/dev/null; kill $XPID 2>/dev/null
