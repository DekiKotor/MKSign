"""Report Linux namespace prerequisites without launching legacy components."""
import json
from pathlib import Path
import shutil
import subprocess
import sys


def attempt(command):
    try:
        result = subprocess.run(command, capture_output=True, text=True, timeout=5)
    except (OSError, subprocess.TimeoutExpired) as error:
        return {"available": False, "reason": str(error)}
    reason = (result.stderr or result.stdout).strip()
    return {"available": result.returncode == 0, "reason": reason[:300]}


def read_control(path):
    try:
        return Path(path).read_text(encoding="ascii").strip()
    except OSError:
        return None


def probe():
    unshare = shutil.which("unshare")
    result = {
        "status": "ISOLATION_UNAVAILABLE",
        "bubblewrap": shutil.which("bwrap"),
        "kernel_controls": {
            "unprivileged_userns_clone": read_control("/proc/sys/kernel/unprivileged_userns_clone"),
            "max_user_namespaces": read_control("/proc/sys/user/max_user_namespaces"),
        },
        "namespaces": {},
    }
    if unshare:
        checks = {
            "user": [unshare, "--user", "--map-root-user", "/usr/bin/true"],
            "mount": [unshare, "--mount", "/usr/bin/true"],
            "network": [unshare, "--net", "/usr/bin/true"],
        }
        result["namespaces"] = {name: attempt(command) for name, command in checks.items()}
    else:
        result["namespaces"] = {name: {"available": False, "reason": "unshare unavailable"}
                                for name in ("user", "mount", "network")}
    if result["bubblewrap"] and all(item["available"] for item in result["namespaces"].values()):
        result["status"] = "ISOLATION_PREREQUISITES_AVAILABLE"
    return result


if __name__ == "__main__":
    report = probe()
    print(json.dumps(report, sort_keys=True))
    sys.exit(0 if report["status"] == "ISOLATION_PREREQUISITES_AVAILABLE" else 13)
