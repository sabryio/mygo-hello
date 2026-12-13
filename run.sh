#!/bin/bash
# Runs Hello, MyGo on a machine without a display and without a new enough
# GTK: GTK 4.14.2 (with its own glibc) lives in a private prefix, and the
# binary runs through that prefix's loader. Nothing is installed system-wide
# and no root is needed. Usage: ./run.sh [out.png]
set -u
here=$(cd "$(dirname "$0")" && pwd)
out=${1:-$here/screens/live.png}
SR=${SR:-/home/sandbox/sysroot}
LD=$SR/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2
export PATH=/home/sandbox/toolchain/go/bin:$PATH
export GOFLAGS=-mod=mod

( cd "$here/src" && go build -buildmode=pie -o "$here/hello" . ) || exit 1

export DISPLAY=:99 GDK_BACKEND=x11
export XDG_DATA_DIRS=$SR/usr/share:/usr/share
export XDG_CONFIG_HOME=/tmp/xdgconfig XDG_CACHE_HOME=/tmp/xdgcache HOME=${HOME:-/tmp}
rm -f /tmp/.X99-lock
Xvfb :99 -screen 0 1400x900x24 -nolisten tcp >/tmp/xvfb.log 2>&1 &
XPID=$!
sleep 2
"$LD" --library-path "$SR/usr/lib/x86_64-linux-gnu" "$here/hello" >/tmp/app.log 2>&1 &
APP=$!
sleep 6
WID=$(xdotool search --name "Hello, MyGo" | head -1)
if [ -z "$WID" ]; then echo "no window: see /tmp/app.log"; tail -5 /tmp/app.log; kill $XPID; exit 1; fi
eval $(xdotool getwindowgeometry --shell "$WID")
scrot -o /tmp/grab.png && magick /tmp/grab.png -crop "${WIDTH}x${HEIGHT}+${X}+${Y}" +repage "png:$out"
echo "screenshot: $out"
kill $APP 2>/dev/null; sleep 0.5; kill -9 $APP 2>/dev/null; kill $XPID 2>/dev/null
