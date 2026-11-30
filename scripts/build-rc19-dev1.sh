#!/usr/bin/env bash
set -euo pipefail
umask 077
export GIT_PAGER=cat PAGER=cat GIT_TERMINAL_PROMPT=0 GOTOOLCHAIN=local
unset GOFLAGS JAVA_TOOL_OPTIONS _JAVA_OPTIONS JDK_JAVA_OPTIONS
[[ $# == 3 ]] || { echo 'Usage: build-rc19-dev1.sh ORIGINAL_RC18_EXE PRIVATE_NPAPI_DIR NEW_OUTPUT_DIR' >&2; exit 2; }
carrier=$(realpath -- "$1")
inputs=$(realpath -- "$2")
out=$(realpath -m -- "$3")
repo=$(git -C "$(dirname -- "$0")" rev-parse --show-toplevel)
[[ -z $(git -C "$repo" status --porcelain --untracked-files=no) ]]
printf '%s  %s\n' a9998b569d8bb01f96c993de6a9d796d3e0fe0558b2d1b579b2993845bb70c65 "$carrier" | sha256sum -c -
mkdir -- "$out"
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
git -C "$repo" rev-parse HEAD > "$out/source-commit.txt"
git -C "$repo" archive HEAD | tar -xf - -C "$work"
cd "$work/npapi"
while read -r hash file; do
  if [[ ! -f "$file" ]]; then install -D -m 600 -- "$inputs/$file" "$file"; fi
done < ../docs/RC19-BUILD-INPUTS.sha256
sha256sum -c ../docs/RC19-BUILD-INPUTS.sha256
python3 shell/build.py
sha256sum -c ../docs/RC19-BUILD-INPUTS.sha256
node --test shell/tests/*.test.js | tee "$out/shell-tests.log"
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go test ./... -run '^(TestJavaWarmup|TestJavaExpiration|TestShell|TestGeneralShellUpgrade|TestJavaInitializationNotice|TestJavaControlPanel|TestCompletionSettings|TestCustomJava|TestGeneral|TestMiddleware|TestJavaAcceptance|TestInstitutionalCatalog|TestCatalogAgent|TestNativeRegistryBackup|TestFixtureCleanupOwnership)' -count=1 -v | tee "$out/go-tests.log"
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -trimpath -o "$out/windows-386.exe" .
python3 rewrap.py --old "$carrier" --stub "$out/windows-386.exe" --out "$out/MKSign-Application-RC19-dev2.exe" --payload-sha256 f0f8fe3e5816ca4c6e9401a8a8353a5579ee4d91d7a7038f5e67bd11e28f4f37
GOOS=windows GOARCH=386 CGO_ENABLED=0 go test -c -trimpath -o "$out/MKSign-RC19-Windows-Tests.exe" .
