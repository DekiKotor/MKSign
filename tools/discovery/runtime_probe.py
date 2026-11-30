#!/usr/bin/env python3
"""Inspect an owner-extracted Java and browser pair without executing either."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import struct

JAVA_UPDATES = {
    "W1": (291,), "W2": (291,), "W3": (261, 251), "L1": (261,), "L2": (251,),
}
FILES = {
    "windows": ("bin/java.exe", ("bin/plugin2/npjp2.dll", "bin/npjp2.dll")),
    "linux": ("bin/java", ("lib/i386/libnpjp2.so",)),
}
BROWSER = {"W1": "palemoon.exe", "W2": "firefox.exe", "L1": "firefox", "L2": "firefox"}


def binary(path):
    with path.open("rb") as stream:
        header = stream.read(64)
        if header.startswith(b"MZ") and len(header) == 64:
            offset = struct.unpack_from("<I", header, 60)[0]
            stream.seek(offset)
            pe = stream.read(6)
            if len(pe) != 6 or not pe.startswith(b"PE\0\0"):
                raise ValueError(f"invalid PE header: {path.name}")
            cpu = struct.unpack_from("<H", pe, 4)[0]
            fmt = "PE"
        elif header.startswith(b"\x7fELF") and len(header) >= 20 and header[5] == 1:
            cpu = struct.unpack_from("<H", header, 18)[0]
            if (header[4], cpu) not in ((1, 3), (2, 62)):
                raise ValueError(f"inconsistent or unsupported ELF target: {path.name}")
            cpu = {3: 0x14C, 62: 0x8664}[cpu]
            fmt = "ELF"
        else:
            raise ValueError(f"unsupported binary format: {path.name}")
        stream.seek(0)
        return {"format": fmt, "architecture": {0x14C: "x86", 0x8664: "x86_64"}.get(cpu, "other"),
                "sha256": hashlib.file_digest(stream, "sha256").hexdigest()}


def probe(row, jre, browser):
    jre_path, plugins = FILES["windows" if row.startswith("W") else "linux"]
    with (jre / "release").open(encoding="utf-8") as stream:
        release = stream.read(65537)
    if len(release) > 65536:
        raise ValueError("oversized Java release file")
    match = re.search(r'^JAVA_VERSION="1\.8\.0_(\d+)(?:-b\d+)?"$', release, re.M)
    if not match or int(match[1]) not in JAVA_UPDATES[row]:
        raise ValueError(f"Java archive version does not match {row}")
    plugin = next((jre / p for p in plugins if (jre / p).is_file()), None)
    if plugin is None:
        raise ValueError("required Oracle NPAPI library is absent")
    expected_browser = BROWSER.get(row)
    if browser.name.lower() not in ([expected_browser] if expected_browser else ["palemoon.exe", "firefox.exe"]):
        raise ValueError("browser name does not match candidate row")
    files = {"java": binary(jre / jre_path), "plugin": binary(plugin), "browser": binary(browser)}
    fmt = "PE" if row.startswith("W") else "ELF"
    if any(value["architecture"] != "x86" or value["format"] != fmt for value in files.values()):
        raise ValueError("all components must match the row's x86 operating-system ABI")
    return {"row": row, "status": "STATIC_PASS", "java_release_version": match[0].split("=", 1)[1].strip('"'),
            "files": files, "plugin_discovery": "UNTESTED", "applet_roundtrip": "UNTESTED",
            "portal_acceptance": "UNTESTED", "provenance": "CALLER_MUST_VERIFY"}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--row", required=True, choices=JAVA_UPDATES)
    parser.add_argument("--java", type=Path, required=True, help="private extracted JRE directory")
    parser.add_argument("--browser", type=Path, required=True, help="private extracted browser executable")
    args = parser.parse_args()
    try:
        print(json.dumps(probe(args.row, args.java, args.browser), indent=2))
    except (OSError, ValueError) as error:
        print(json.dumps({"row": args.row, "status": "BLOCKED", "reason": str(error)}))
        return 11
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
