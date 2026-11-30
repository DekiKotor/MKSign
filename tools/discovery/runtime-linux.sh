#!/bin/sh
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
if [ "${1:-}" = "--fixture-session" ]; then
  shift
  exec python3 "$here/private_lab.py" "$@"
fi
python3 "$here/runtime_probe.py" "$@"
if ! command -v bwrap >/dev/null 2>&1; then
  python3 "$here/isolation_probe.py" >&2 || true
  printf '%s\n' 'BLOCKED: bubblewrap is unavailable' >&2
  exit 13
fi
if ! bwrap --unshare-all --new-session --die-with-parent --ro-bind /usr /usr \
    --symlink usr/lib /lib --symlink usr/lib64 /lib64 --proc /proc --dev /dev /usr/bin/true; then
  python3 "$here/isolation_probe.py" >&2 || true
  printf '%s\n' 'BLOCKED: private namespaces unavailable' >&2
  exit 13
fi
printf '%s\n' 'Namespaces available. Private display, browser lifecycle and Java roundtrip require a lab session.' >&2
exit 18
