import hashlib
from pathlib import Path
import sys
import tempfile
import unittest
import zipfile

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools/discovery"))
from private_lab import unpack


class ImportTest(unittest.TestCase):
    def test_good_tampered_and_escape(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dest = root / "destination"
            dest.mkdir()
            archive = root / "test.zip"
            for entry in ["bin/java", "../escape", "/abs", "x\\y"]:
                with zipfile.ZipFile(archive, "w") as z:
                    z.writestr(entry, "test")
                digest = hashlib.sha256(archive.read_bytes()).hexdigest()
                with self.assertRaisesRegex(ValueError, "checksum"):
                    unpack(archive, "0"*64, dest)
                if entry == "bin/java":
                    unpack(archive, digest, dest)
                    self.assertEqual((dest/entry).read_text(), "test")
                else:
                    with self.assertRaisesRegex(ValueError, "path"):
                        unpack(archive, digest, dest)
