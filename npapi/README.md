# NPAPI foundation

This source import preserves P1.4 behavior. See [the P1.5 baseline](../docs/NPAPI-BASELINE.md) for observed results and unresolved constraints. `UPSTREAM-P1.4.md` and `TEST-RESULTS.txt` are historical supplied material, not results of this checkout. `P1.4-SHA256SUMS.txt` describes the original archive layout and is checked **in the extracted archive**, not in this rearranged source tree.

## Generated embed inputs

Run from `npapi/`. Generate the extension from its checked-in source:

```sh
python3 - <<'PY'
from pathlib import Path
from zipfile import ZipFile, ZIP_DEFLATED

with ZipFile("assets/ujp-compat.xpi", "w", ZIP_DEFLATED) as z:
    z.writestr("install.rdf", Path("adapter/install.rdf").read_bytes())
    z.writestr("bootstrap.js", Path("adapter/bootstrap-prefix.js").read_bytes()
               + b"\n" + Path("adapter/repair.js").read_bytes())
PY
```

The fixture source is `assets/FixtureApplet.java`. Compile it with a JDK targeting Java 8, package the resulting class as `assets/fixture.jar`, and use `jarsigner` with a disposable test-only signing identity stored outside Git. The original signing key was not supplied; byte-identical regeneration of the original signed JAR requires that key and the original build/signing inputs. For an exact baseline comparison, extract the verified correction archive outside Git, run `sha256sum -c SHA256SUMS.txt` there, then copy its verified `source/assets/fixture.jar` and `source/assets/ujp-compat.xpi` into this directory.

## Tests and packaging

```sh
node adapter/test.js
node fixture-test.js
go test ./...
mkdir -p stubs out
GOOS=windows GOARCH=386 CGO_ENABLED=0 go build -trimpath -o stubs/windows-386.exe .
python3 package.py --platform windows --stub stubs/windows-386.exe \
  --browser "$W_BROWSER" --java "$W_JAVA" --out out/MKSign.exe
```

Go 1.23+ and both embed inputs are needed for Go tests/builds. The optional DOM test, `python3 adapter/dom-test.py`, needs Playwright and Chromium; it uses synthetic markup and blocks all network requests. A rebuild is not asserted to reproduce the original stub bytes. Use the **verified original stub** from the correction archive and the verified external browser/JRE roots when reproducing the frozen P1.5 package. Set `W_BROWSER` to the exact P1.4 browser tree and `W_JAVA` to the complete verified 8u291 x86 runtime tree. Never commit those component directories or generated stubs. For payload-preserving launcher replacement, see the supplied `rewrap.py --help`; rewrap does not replace Java.
