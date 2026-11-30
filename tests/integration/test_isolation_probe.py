from pathlib import Path
import subprocess
import sys
import unittest
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools/discovery"))
import isolation_probe


class IsolationProbeTest(unittest.TestCase):
    def test_attempt_reports_success_and_bounded_failure(self):
        with mock.patch.object(subprocess, "run") as run:
            run.return_value = subprocess.CompletedProcess([], 0, "", "")
            self.assertEqual(isolation_probe.attempt(["test"]), {"available": True, "reason": ""})
            run.return_value = subprocess.CompletedProcess([], 1, "", "x" * 500)
            report = isolation_probe.attempt(["test"])
            self.assertFalse(report["available"])
            self.assertEqual(len(report["reason"]), 300)

    def test_probe_requires_bubblewrap_and_all_namespaces(self):
        with mock.patch.object(isolation_probe.shutil, "which") as which, \
             mock.patch.object(isolation_probe, "attempt") as attempt, \
             mock.patch.object(isolation_probe, "read_control", return_value="1"):
            which.side_effect = lambda name: "/usr/bin/" + name
            attempt.return_value = {"available": True, "reason": ""}
            self.assertEqual(isolation_probe.probe()["status"],
                             "ISOLATION_PREREQUISITES_AVAILABLE")
            attempt.side_effect = [
                {"available": True, "reason": ""},
                {"available": False, "reason": "denied"},
                {"available": True, "reason": ""},
            ]
            self.assertEqual(isolation_probe.probe()["status"], "ISOLATION_UNAVAILABLE")


if __name__ == "__main__":
    unittest.main()
