#!/usr/bin/env python3
"""Inventory the two hash-pinned UJP references without running their contents."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import zipfile

ZIP_ROOT = "UJP-Token-Setup/files/"
FILES = (
    "Setup-UJP.ps1", "IE-UJP.vbs", "IDPrimePKCS11.dll",
    "certs/rootg2.crt", "certs/KIBSTrustIssuingQsigCAG3.crt",
    "certs/KIBSTrustIssuingQsealCAG3.crt",
    "installers/IDGo800_PKCS11_Library_x64.msi",
    "installers/KIBSTrust-SAC-x64-10_9-R1.msi", "installers/jre-8u291-windows-i586.exe",
)
X64 = "installers/jre-8u291-windows-x64.exe"
KNOWN = (
    "3c6b543ba2752d4c42d71d373edc074466fcf27536ebbcc2490a62e0b841a5c9",
    "1873d4daf6e6e0d16a5680dafd8c0c99f5d58e3762b336bf4c77e5382a42dd62",
)


def output(tool, *args, required=True):
    process = subprocess.run([tool, *map(str, args)], capture_output=True, text=True,
                             errors="replace", timeout=120, check=required)
    return process.returncode, process.stdout + process.stderr


def fingerprint(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def fingerprints(root, paths):
    return {name: fingerprint(root / name) for name in paths}


def signer(tool, path):
    if not tool:
        return {"status": "NOT_CHECKED"}
    code, result = output(tool, "verify", "-in", path, required=False)
    return {
        "exit_code": code,
        "subjects": [entry.strip() for entry in re.findall(r"^\s*Subject:\s*(.+)$", result, re.M)],
        "result": ("TOOL_VERIFIED" if code == 0 else
                   "NO_SIGNATURE" if "No signature found" in result else "VERIFICATION_FAILED"),
    }


def msi_files(tool, root, name):
    if not tool:
        return {"status": "NOT_CHECKED"}
    _, table = output(tool, "export", root / name, "File")
    lines = table.splitlines()
    filenames = [line.split("\t")[2].split("|")[-1] for line in lines[3:] if line.count("\t") >= 2]
    return {
        "status": "FILE_TABLE_READ",
        "file_count": len(filenames),
        "relevant_files": sorted({x for x in filenames if re.search("pkcs|etoken|idprime|^gc", x, re.I)}),
    }


def java_inventory(seven_zip, objdump, bspatch, staging, installer):
    if not bspatch:
        return {"status": "BSPATCH_NOT_AVAILABLE"}

    def demux(source, archive_type, member, target):
        with target.open("wb") as stream:
            subprocess.run([seven_zip, "x", f"-t{archive_type}", "-so", str(source), member],
                           stdout=stream, stderr=subprocess.PIPE, timeout=120, check=True)

    inner, msi = staging / "java-wrapper.exe", staging / "java.msi"
    cab, container = staging / "java.cab", staging / "installer.exe"
    patch, base = staging / "delta", staging / "base.zip"
    derived = staging / "java-8u291-x86.zip"
    demux(installer, "PE", ".rsrc/RCDATA/100", inner)
    demux(inner, "PE", ".rsrc/1033/JAVA_INSTALLER/103", msi)
    demux(msi, "Compound", "Data1.cab", cab)
    demux(cab, "Cab", "installerexe", container)
    demux(container, "PE", ".rsrc/1033/RCDATA/5", patch)
    demux(container, "PE", ".rsrc/1033/RCDATA/6", base)
    output(bspatch, base, derived, patch)
    with zipfile.ZipFile(derived) as archive:
        release = archive.read("release").decode()
        java_version = re.search(r'^JAVA_VERSION="([^"]+)"$', release, re.M)[1]
        if java_version != "1.8.0_291":
            raise ValueError("derived Java archive is not 8u291")
        artifacts = {}
        for member in ("bin/java.exe", "bin/plugin2/npjp2.dll"):
            target = staging / Path(member).name
            with archive.open(member) as stream, target.open("wb") as out:
                shutil.copyfileobj(stream, out)
            _, pe = output(objdump, "-p", target)
            artifacts[member] = {
                "format": re.search(r"file format (\S+)", pe)[1],
                "sha256": fingerprint(target),
                "imports": sorted(set(re.findall(r"DLL Name:\s*(\S+)", pe))),
            }
    return {"status": "STATIC_PASS", "java_version": java_version, "installer_pe_build": "1.8.0_291-b10",
            "derived_archive_sha256": fingerprint(derived), "members": artifacts,
            "plugin_discovery": "UNTESTED"}


def inspect(zip_path, nsis_path, seven_zip, objdump, signing_tool, msi_info, bspatch):
    for path, intended in zip((zip_path, nsis_path), KNOWN, strict=True):
        if fingerprint(path) != intended:
            raise ValueError("reference hash differs from specification")
    with tempfile.TemporaryDirectory(prefix="mksign-discovery-") as work:
        staging = Path(work)
        from_zip, from_exe = staging / "zip", staging / "nsis"
        with zipfile.ZipFile(zip_path) as source:
            for name in FILES:
                dst = from_zip / name
                dst.parent.mkdir(parents=True, exist_ok=True)
                with source.open(ZIP_ROOT + name) as stream, dst.open("wb") as target:
                    shutil.copyfileobj(stream, target)
        output(seven_zip, "x", "-y", f"-o{from_exe}", nsis_path, *FILES, X64)
        zip_files = fingerprints(from_zip, FILES)
        nsis_files = fingerprints(from_exe, (*FILES, X64))
        _, dll = output(objdump, "-p", from_exe / "IDPrimePKCS11.dll")
        formats = re.findall(r"file format (\S+)", dll)
        forwarders = re.findall(r"Forwarder RVA -- (\S+)", dll)
        return {
            "reference_hashes": {"zip": KNOWN[0], "nsis": KNOWN[1]},
            "zip_member_sha256": zip_files,
            "nsis_member_sha256": nsis_files,
            "differing_shared_members": [name for name in FILES if zip_files[name] != nsis_files[name]],
            "forwarding_dll": {
                "format": formats[0],
                "target_modules": sorted({member.split(".")[0] for member in forwarders}),
                "forwarder_count": len(forwarders),
                "sample_forwarded_functions": forwarders[:5],
                "import_modules": sorted(set(re.findall(r"DLL Name:\s*(\S+)", dll))),
            },
            "authenticode": {"wrapper": signer(signing_tool, nsis_path), **{
                name: signer(signing_tool, from_exe / name) for name in (*FILES, X64)
                if name.endswith((".msi", ".exe", ".dll"))
            }},
            "msi_file_tables": {name: msi_files(msi_info, from_exe, name) for name in FILES if name.endswith(".msi")},
            "java8u291_x86": java_inventory(seven_zip, objdump, bspatch, staging,
                                              from_exe / "installers/jre-8u291-windows-i586.exe"),
            "execution": "STATIC_ONLY",
        }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--zip", type=Path, required=True)
    parser.add_argument("--exe", type=Path, required=True)
    parser.add_argument("--seven-zip", default=shutil.which("7zz") or shutil.which("7z") or "7z")
    parser.add_argument("--objdump", default="objdump")
    parser.add_argument("--osslsigncode", default=shutil.which("osslsigncode"))
    parser.add_argument("--msiinfo", default=shutil.which("msiinfo"))
    parser.add_argument("--bspatch", default=shutil.which("bspatch"))
    args = parser.parse_args()
    result = inspect(args.zip.resolve(), args.exe.resolve(), args.seven_zip, args.objdump,
                     args.osslsigncode, args.msiinfo, args.bspatch)
    print(json.dumps(result, indent=2, sort_keys=True))


if __name__ == "__main__":
    main()
