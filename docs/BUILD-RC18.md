# Reproduce the RC18-dev1 private Windows build

Use Go 1.23.12 linux/amd64, JDK 21.0.13.1, Node.js with the built-in test runner, Python 3, Git, and GNU coreutils. Use the exact development commit in a clean Git checkout. Point JAVA_HOME and GOROOT at the pinned toolchains.

```sh
scripts/build-rc18-dev1.sh /path/to/verified-RC18.exe /path/to/authorized/npapi /path/to/new-output
```

The script archives tracked sources into a disposable build tree, restores only missing embed inputs, validates the manifest, runs focused tests, builds Windows 386 with CGO disabled, and rewraps the original verified payload. It does not acquire or redistribute private inputs.

- Original RC18 carrier: obtain from authorized internal artifact storage; the script checks the whole executable and embedded payload.
- `fixture.jar`: project fixture source is tracked in `npapi/assets/FixtureApplet.java`; use the exact authorized signed fixture from the original build.
- `ujp-compat.xpi`: use the verified original extension artifact from the authorized RC18 build inputs; complete reproducible source provenance for this generated input is not established.
- `catalog-agent.jar`: source and ASM-pinned build instructions are in `npapi/catalog-agent/`; use the matching original generated input.
- `sectigo-r46.pem`, `ev-r36.pem`: use the approved RC18 trust artifacts, not arbitrary replacements.
- `app-shell.xpi`: tracked derivative, reproducible with `python3 shell/build.py` under `npapi/`.
- `MKSignTokenProbe.class`: tracked generated class; source is `npapi/rc/MKSignTokenProbe.java`.

The manifest records all required embed hashes. The historical Rust preview is a separate target (`cargo build --workspace --locked --release`); it is not the Windows compatibility launcher.
