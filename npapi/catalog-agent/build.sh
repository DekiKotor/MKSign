#!/bin/sh
set -eu
asm=$(realpath "$1")
printf '%s  %s\n' 876eab6a83daecad5ca67eb9fcabb063c97b5aeb8cf1fca7a989ecde17522051 "$asm" | sha256sum -c -
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
javac --release 8 -cp "$asm" -d "$tmp" catalog-agent/Agent.java
(cd "$tmp"; unzip -qo "$asm"; rm -f module-info.class)
printf 'Premain-Class: mksign.catalog.Agent\nBoot-Class-Path: catalog-agent.jar\n\n' > "$tmp/manifest"
jar cfm assets/catalog-agent.jar "$tmp/manifest" -C "$tmp" mksign -C "$tmp" org
