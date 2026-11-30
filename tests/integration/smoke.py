#!/usr/bin/env python3
"""Inspect the CLI/broker contract using only built-in synthetic data."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

FIXTURES = Path(__file__).resolve().parents[1] / "fixtures"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binaries", type=Path)
    args = parser.parse_args()
    suffix = ".exe" if os.name == "nt" else ""
    with tempfile.TemporaryDirectory(prefix="mksign-smoke-") as temp:
        sandbox = Path(temp)
        env = {**os.environ, "XDG_DATA_HOME": temp}

        def run(*params, expected=0, binary="mksign"):
            command = [str((args.binaries / (binary + suffix)).resolve()), *map(str, params)]
            proc = subprocess.run(command, env=env, capture_output=True, text=True, timeout=20)
            assert proc.returncode == expected, (command, proc.returncode, proc.stderr)
            return json.loads(proc.stdout) if proc.stdout else None

        assert run("profiles", "validate")["status"] == "VALID_CANDIDATES"
        assert len(run("profiles", "list", "--json")["institutions"]) == 2
        assert run("doctor", "--json")["production_isolation"] == "NOT_IMPLEMENTED"
        for portal in ("ujp-etax", "ujp-eservices"):
            assert run("portal", "check", "--id", portal, "--json")["acceptance"] == "UNTESTED"
            run("portal", "launch", "--id", portal, expected=10)
        assert run("self-test")["status"] == "LOCAL_PASS"
        assert run("--synthetic-self-test", binary="mksign-broker")["scope"] == "SYNTHETIC_PKCS12"
        run("diagnostics", "export", "--output", sandbox / "report.json")
        report = json.loads((sandbox / "report.json").read_text())
        assert "atr" not in json.dumps(report).lower()
        run("reset", "--app-data-only", expected=15)
        if os.name != "nt":
            assert run("components", "verify")["active_synthetic_fixture"] is None
            inputs = ("components", "import", "--synthetic", "--manifest",
                      FIXTURES / "component.manifest.json", "--signature", FIXTURES / "component.manifest.sig")
            run(*inputs, "--file", FIXTURES / "component.zip")
            (sandbox / "bad.zip").write_bytes(b"tampered")
            run(*inputs, "--file", sandbox / "bad.zip", expected=12)
            assert run("components", "verify")["active_synthetic_fixture"]["revision"] == 1
            run("reset", "--app-data-only", "--yes")
            assert run("components", "verify")["active_synthetic_fixture"] is None
    print("CLI, broker and fail-closed portal smoke tests passed")


if __name__ == "__main__":
    main()
