"""Linux synthetic NPAPI experiment. All browser processes run inside bubblewrap."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import signal
import stat
import subprocess
import tempfile
import zipfile

from runtime_probe import probe


def unpack(archive, digest, destination):
    """Copy the verified input before parsing it. The caller owns an empty private stage."""
    with tempfile.TemporaryFile() as snapshot, archive.open("rb") as source:
        hasher = hashlib.sha256()
        size = 0
        while block := source.read(1024 * 1024):
            size += len(block)
            if size > 512 * 1024**2:
                raise ValueError("component too large")
            hasher.update(block)
            snapshot.write(block)
        if hasher.hexdigest() != digest:
            raise ValueError("component checksum mismatch")
        snapshot.seek(0)
        with zipfile.ZipFile(snapshot) as package:
            entries = package.infolist()
            if len(entries) > 20000 or sum(e.file_size for e in entries) > 1024**3:
                raise ValueError("component expansion limit exceeded")
            seen = set()
            for entry in entries:
                parts = entry.filename.rstrip("/").split("/")
                if any(p in ("", ".", "..") or "\\" in p or ":" in p for p in parts):
                    raise ValueError("invalid archive path")
                path = destination.joinpath(*parts)
                mode = entry.external_attr >> 16
                if path in seen or stat.S_IFMT(mode) not in (0, stat.S_IFDIR, stat.S_IFREG):
                    raise ValueError("duplicate or special archive entry")
                seen.add(path)
                if entry.is_dir():
                    path.mkdir(parents=True, exist_ok=True)
                else:
                    path.parent.mkdir(parents=True, exist_ok=True)
                    with package.open(entry) as src, path.open("xb") as dst:
                        shutil.copyfileobj(src, dst)
                    path.chmod(0o700 if mode & 0o111 else 0o600)


def run(args):
    with tempfile.TemporaryDirectory(prefix="mksign-lab-") as temp:
        root = Path(temp)
        for name in ("java", "browser"):
            target = root / name
            target.mkdir()
            unpack(getattr(args, name), getattr(args, name + "_sha256"), target)
        probe(args.row, root / "java", root / "browser/firefox")
        fixture = root / "fixture"
        fixture.mkdir()
        original = Path(__file__).resolve().parents[2] / "tests/fixtures/applet"
        for file in ("index.html", "fixture.js"):
            shutil.copyfile(original / file, fixture / file)
        shutil.copyfile(args.jar, fixture / "fixture.jar")
        cmd = ["bwrap", "--unshare-all", "--die-with-parent", "--new-session",
               "--clearenv", "--ro-bind", "/usr", "/usr", "--proc", "/proc",
               "--dev", "/dev", "--tmpfs", "/tmp", "--dir", "/home/test",
               "--setenv", "HOME", "/home/test", "--setenv", "PATH", "/usr/bin:/bin",
               "--setenv", "DISPLAY", ":42", "--setenv", "JAVA_HOME", "/java",
               "--setenv", "MOZ_PLUGIN_PATH", "/java/lib/i386",
               "--setenv", "PYTHONDONTWRITEBYTECODE", "1"]
        for name in ("bin", "lib", "lib64", "lib32"):
            if Path("/" + name).exists():
                cmd.extend(["--ro-bind", "/" + name, "/" + name])
        for name in ("java", "browser", "fixture"):
            cmd.extend(["--ro-bind", str(root / name), "/" + name])
        cmd.extend(["--ro-bind", str(Path(__file__).with_name("fixture_session.py").resolve()),
                    "/session.py", "--chdir", "/tmp", "/usr/bin/python3", "/session.py"])
        child = subprocess.Popen(cmd, start_new_session=True)
        try:
            return child.wait(timeout=100)
        finally:
            if child.poll() is None:
                os.killpg(child.pid, signal.SIGKILL)
                child.wait()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--row", choices=("L1", "L2"), required=True)
    for component in ("java", "browser"):
        parser.add_argument("--" + component, type=Path, required=True)
        parser.add_argument("--" + component + "-sha256", required=True)
    parser.add_argument("--jar", type=Path, required=True)
    try:
        raise SystemExit(run(parser.parse_args()))
    except (ValueError, OSError, zipfile.BadZipFile, subprocess.TimeoutExpired) as error:
        print(json.dumps({"status": "BLOCKED", "reason": str(error)}))
        raise SystemExit(13)
