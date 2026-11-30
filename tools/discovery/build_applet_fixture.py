#!/usr/bin/env python3
"""Build and sign the original, local-only applet fixture with a modern JDK."""
import argparse
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2] / "tests" / "fixtures" / "applet"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--jdk", type=Path, required=True, help="trusted JDK 11–24, used only to build the fixture")
    parser.add_argument("--output", type=Path, required=True, help="new directory outside the source tree")
    args = parser.parse_args()
    destination = args.output.resolve()
    if destination.exists():
        parser.error("output directory must not already exist")

    def run(tool, *params):
        name = tool + (".exe" if os.name == "nt" else "")
        subprocess.run([args.jdk.resolve() / "bin" / name, *map(str, params)],
                       check=True, timeout=90)

    with tempfile.TemporaryDirectory(prefix="mksign-applet-") as work:
        stage = Path(work)
        manifest = stage / "MANIFEST.MF"
        manifest.write_bytes(b"Manifest-Version: 1.0\r\nPermissions: sandbox\r\nApplication-Name: MKSign Synthetic Fixture\r\n\r\n")
        run("javac", "--release", "8", "-d", stage, ROOT / "FixtureApplet.java")
        archive = stage / "fixture.jar"
        run("jar", "cfm", archive, manifest, "-C", stage, "FixtureApplet.class")
        store, password = stage / "fixture.p12", secrets.token_hex(18)
        # This disposable build key is generated from scratch and never used for real artifacts.
        run("keytool", "-genkeypair", "-alias", "fixture", "-keyalg", "RSA", "-keysize", "2048",
            "-sigalg", "SHA256withRSA", "-validity", "30", "-dname", "CN=MKSign Synthetic Fixture",
            "-storetype", "PKCS12", "-keystore", store, "-storepass", password)
        run("jarsigner", "-keystore", store, "-storepass", password, archive, "fixture")
        run("jarsigner", "-verify", archive)
        destination.mkdir(parents=True)
        for source in [archive, ROOT / "index.html", ROOT / "fixture.js"]:
            shutil.copyfile(source, destination / source.name)


if __name__ == "__main__":
    main()
