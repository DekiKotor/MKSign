"""Create an explicit diagnostic trust store; never modify the pinned runtime."""
import argparse
import hashlib
import pathlib
import shutil
import ssl
import subprocess

p = argparse.ArgumentParser()
p.add_argument("jre", type=pathlib.Path)
p.add_argument("output", type=pathlib.Path)
a = p.parse_args()
root = pathlib.Path(__file__).with_name("sectigo-r46.pem")
der = ssl.PEM_cert_to_DER_cert(root.read_text())
if hashlib.sha256(der).hexdigest() != "7bb647a62aeeac88bf257aa522d01ffea395e0ab45c73f93f65654ec38f25a06":
    p.error("unexpected R46 certificate")
original = a.jre / "lib/security/cacerts"
keytool = a.jre / "bin" / ("keytool.exe" if (a.jre / "bin/keytool.exe").is_file() else "keytool")
with original.open("rb") as src, a.output.open("xb") as dst:
    shutil.copyfileobj(src, dst)
try:
    subprocess.run([str(keytool.resolve()), "-importcert", "-noprompt", "-alias",
                    "mksign-sectigo-r46", "-file", str(root), "-keystore",
                    str(a.output), "-storepass", "changeit"], check=True)
except BaseException:
    a.output.unlink()
    raise
print(hashlib.sha256(a.output.read_bytes()).hexdigest(), a.output)
