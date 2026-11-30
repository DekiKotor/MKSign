import importlib.util
from pathlib import Path
import tempfile
import unittest

SOURCE = Path(__file__).resolve().parents[2] / "tools" / "discovery" / "runtime_probe.py"
SPEC = importlib.util.spec_from_file_location("runtime_probe", SOURCE)
probe = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(probe)


def elf32():
    data = bytearray(64)
    data[:7] = b"\x7fELF\x01\x01\x01"
    data[18] = 3
    return data


def pe32():
    data = bytearray(70)
    data[:2] = b"MZ"
    data[60] = 64
    data[64:] = b"PE\0\0\x4c\x01"
    return data


class RuntimeProbeTests(unittest.TestCase):
    def test_linux_251_and_261_static_probes(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for name in ("bin/java", "lib/i386/libnpjp2.so", "firefox"):
                path = root / name
                path.parent.mkdir(exist_ok=True, parents=True)
                path.write_bytes(elf32())
            for row, version in (("L2", 251), ("L1", 261)):
                (root / "release").write_text(f'JAVA_VERSION="1.8.0_{version}"\n')
                self.assertEqual(probe.probe(row, root, root / "firefox")["plugin_discovery"], "UNTESTED")
            (root / "release").write_text('JAVA_VERSION="1.8.0_291"\n')
            with self.assertRaisesRegex(ValueError, "version"):
                probe.probe("L2", root, root / "firefox")
            (root / "lib/i386/libnpjp2.so").unlink()
            (root / "release").write_text('JAVA_VERSION="1.8.0_251"\n')
            with self.assertRaisesRegex(ValueError, "NPAPI"):
                probe.probe("L2", root, root / "firefox")

    def test_windows_rejects_wrong_plugin_architecture(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "release").write_text('JAVA_VERSION="1.8.0_291"\n')
            for name in ("bin/java.exe", "bin/plugin2/npjp2.dll", "palemoon.exe"):
                path = root / name
                path.parent.mkdir(exist_ok=True, parents=True)
                path.write_bytes(pe32())
            self.assertEqual(probe.probe("W1", root, root / "palemoon.exe")["status"], "STATIC_PASS")
            broken = pe32()
            broken[-2:] = b"\x64\x86"
            (root / "bin/plugin2/npjp2.dll").write_bytes(broken)
            with self.assertRaisesRegex(ValueError, "ABI"):
                probe.probe("W1", root, root / "palemoon.exe")
