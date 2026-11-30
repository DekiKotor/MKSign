#!/bin/sh
# Local synthetic archive test, no real signing keys or institutional artifacts.
set -eu
base=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT HUP INT TERM
javac --release 8 -d "$tmp" "$base/JarCoverage.java"
printf 'synthetic data only\n' > "$tmp/payload.txt"
jar cf "$tmp/unsigned.jar" -C "$tmp" payload.txt
cp "$tmp/unsigned.jar" "$tmp/signed.jar"
keytool -genkeypair -alias synthetic -dname CN=MKSignSyntheticFixture -keyalg RSA -keysize 2048 -validity 2 -keystore "$tmp/synthetic.p12" -storepass fixture-only -keypass fixture-only >/dev/null 2>&1
jarsigner -keystore "$tmp/synthetic.p12" -storepass fixture-only "$tmp/signed.jar" synthetic >/dev/null 2>&1
run(){ java -cp "$tmp" JarCoverage "$1" "$(sha256sum "$1" | cut -d' ' -f1)"; }
run "$tmp/signed.jar" | grep 'JAR_COVERAGE=PASS'
if run "$tmp/unsigned.jar" > "$tmp/result"; then echo 'unsigned jar wrongly accepted'; exit 1; fi
grep 'JAR_COVERAGE=FAIL' "$tmp/result"
printf 'tampered\n' > "$tmp/payload.txt"
jar uf "$tmp/signed.jar" -C "$tmp" payload.txt
if run "$tmp/signed.jar" > "$tmp/result" 2>&1; then echo 'tampered jar wrongly accepted'; exit 1; fi
grep 'JAR_COVERAGE=FAIL' "$tmp/result"
echo 'Synthetic signed, unsigned and tampered coverage tests PASS; trust not established.'
