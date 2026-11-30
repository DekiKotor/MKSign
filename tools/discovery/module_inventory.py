"""Operator diagnostic: enumerate public certificates using a pinned, trusted PKCS#11 library."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile

from runtime_probe import binary


def call(tool, module, *args):
    proc = subprocess.run([tool, "--module", str(module), *args], stdin=subprocess.DEVNULL,
                          capture_output=True, timeout=15)
    if proc.returncode:
        raise ValueError("module query failed (token removed, unavailable or login required)")
    return proc.stdout


def inventory(module, digest, tool):
    with tempfile.TemporaryDirectory(prefix="mksign-module-") as directory:
        if module.stat().st_size > 32 * 1024**2:
            raise ValueError("module size exceeds limit")
        copy = Path(directory) / module.name
        shutil.copyfile(module, copy)
        identity = binary(copy)
        if identity["sha256"] != digest:
            raise ValueError("module checksum mismatch")
        if binary(tool)["architecture"] != identity["architecture"]:
            raise ValueError("reader and module require matching architectures")
        listing = call(tool, copy, "--list-token-slots").decode(errors="replace")
        slots = re.findall(r"^Slot \d+ \((0x[0-9a-fA-F]+|\d+)\):", listing, re.M)
        if not slots and "Slot " in listing:
            raise ValueError("unrecognized slot listing")
        result = []
        for slot in slots:
            objects = call(tool, copy, "--slot", slot, "--list-objects", "--type", "cert")
            ids = re.findall(rb"^\s*ID:\s*([a-fA-F0-9]+)[ \t]*$", objects, re.M)
            if len(ids) != objects.count(b"Certificate Object"):
                raise ValueError("certificate has no selectable ID")
            if len(set(ids)) != len(ids):
                raise ValueError("ambiguous certificate ID")
            fingerprints = []
            for item in ids:
                der = call(tool, copy, "--slot", slot, "--read-object", "--type", "cert",
                           "--id", item.decode())
                cert = subprocess.run(["openssl", "x509", "-inform", "DER", "-noout"],
                                      input=der, capture_output=True, timeout=5)
                if cert.returncode:
                    raise ValueError("invalid DER certificate")
                fingerprints.append(hashlib.sha256(der).hexdigest())
            result.append({"slot": slot, "certificate_sha256": fingerprints})
        return {"public_objects": result, "issuer_trust": "UNVERIFIED", "private_key_access": "UNTESTED"}


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--module", type=Path, required=True)
    parser.add_argument("--sha256", required=True)
    parser.add_argument("--opensc-tool", type=Path, required=True, help="trusted pkcs11-tool executable")
    args = parser.parse_args()
    try:
        print(json.dumps(inventory(args.module.resolve(), args.sha256, args.opensc_tool.resolve())))
    except (OSError, ValueError, subprocess.TimeoutExpired) as exc:
        sys.exit(str(exc))
