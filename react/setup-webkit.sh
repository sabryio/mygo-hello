#!/bin/bash
# Makes the web frontend run on a machine with GTK 3 (Ubuntu 22.04), no root.
#
# Two things are needed, and both are here:
#
# 1. A private prefix with GTK 4.14.2, WebKitGTK 6.0 and their dependencies,
#    including a newer glibc. The prefix is /home/sandbox/sysroot: the .deb
#    files of Ubuntu 24.04 (noble) main and universe were resolved from their
#    Depends and Pre-Depends and unpacked with dpkg-deb -x, no install. The
#    app is built as a PIE and started through the prefix's own
#    ld-linux-x86-64.so.2, so the prefix's glibc, GTK and WebKit are what it
#    loads, and nothing of the system's is touched.
#
# 2. WebKitGTK starts its web and network processes by absolute path,
#    /usr/lib/x86_64-linux-gnu/webkitgtk-6.0/WebKitWebProcess, which does not
#    exist here and cannot be created without root. This script copies
#    libwebkitgtk-6.0.so.4 and rewrites that 40-character path, in place and
#    to the same length, to a directory in /tmp this script can write. In
#    that directory it puts two small wrappers that exec the real helper
#    through the prefix's loader, and a symlink to WebKit's injected bundle.
set -eu
SR=${SR:-/home/sandbox/sysroot}
[ -d "$SR/usr/lib/x86_64-linux-gnu/webkitgtk-6.0" ] || {
  echo "no WebKitGTK 6.0 in $SR: unpack the noble packages there first" >&2
  exit 1
}

python3 - "$SR" <<'PY'
import os, sys
SR = sys.argv[1]
src = f"{SR}/usr/lib/x86_64-linux-gnu/libwebkitgtk-6.0.so.4"
data = open(src, "rb").read()
old = b"/usr/lib/x86_64-linux-gnu/webkitgtk-6.0"
# The same length as what it replaces: 40 characters with the slash.
new_dir = "/tmp/wk6exec" + "0" * (40 - 1 - len("/tmp/wk6exec")) + "/"
data = data.replace(old + b"/", new_dir.encode())
data = data.replace(old, new_dir[:-1].encode())
os.makedirs("/home/sandbox/wkpatch", exist_ok=True)
out = "/home/sandbox/wkpatch/libwebkitgtk-6.0.so.4"
open(out, "wb").write(data)
os.chmod(out, 0o755)
open("/tmp/wkdir.txt", "w").write(new_dir)
print("patched", out, "->", new_dir)
PY

D=$(cat /tmp/wkdir.txt)
mkdir -p "$D"
LD=$SR/usr/lib/x86_64-linux-gnu/ld-linux-x86-64.so.2
LP=$SR/usr/lib/x86_64-linux-gnu
for p in WebKitNetworkProcess WebKitWebProcess; do
  printf '#!/bin/sh\nexec %s --library-path %s %s/usr/lib/x86_64-linux-gnu/webkitgtk-6.0/%s "$@"\n' \
    "$LD" "$LP" "$SR" "$p" > "$D$p"
  chmod +x "$D$p"
done
ln -sfn "$SR/usr/lib/x86_64-linux-gnu/webkitgtk-6.0/injected-bundle" "$D/injected-bundle"
echo "helpers in $D"
