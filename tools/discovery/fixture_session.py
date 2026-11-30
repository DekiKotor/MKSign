"""Inner session, invoked only inside the lab's private mount/PID/network namespaces."""
import http.server
import os
from pathlib import Path
import subprocess
import time

if os.environ.get("HOME") != "/home/test" or not Path("/session.py").is_file():
    raise SystemExit("Run private_lab.py")

from functools import partial

class Handler(http.server.SimpleHTTPRequestHandler):
    passed = False

    def do_GET(self):
        if self.path == "/fixture.js":
            script = Path("/fixture/fixture.js").read_bytes() + b"""
var timer = setInterval(function() {
 document.getElementById('probe').click();
 if (document.getElementById('result').textContent === 'ROUNDTRIP_PASS') {
   clearInterval(timer); var req = new XMLHttpRequest(); req.open('POST','/result'); req.send('ROUNDTRIP_PASS');
 }
}, 1000);"""
            self.send_response(200)
            self.send_header("Content-Type", "application/javascript")
            self.end_headers()
            self.wfile.write(script)
        else:
            super().do_GET()

    def do_POST(self):
        if self.path == "/result" and self.headers.get("Content-Length") == "14":
            Handler.passed = self.rfile.read(14) == b"ROUNDTRIP_PASS"
        self.send_response(204)
        self.end_headers()


profile = Path("/tmp/browser-profile")
profile.mkdir()
(profile / "user.js").write_text('user_pref("plugin.scan.plid.all", false);' + chr(10))
with http.server.HTTPServer(("127.0.0.1", 0), partial(Handler, directory="/fixture")) as server:
    server.timeout = 0.5
    display = subprocess.Popen(["Xvfb", ":42", "-nolisten", "tcp"])
    try:
        for _ in range(50):
            if Path("/tmp/.X11-unix/X42").exists():
                break
            if display.poll() is not None:
                raise SystemExit("Private display failed")
            time.sleep(.1)
        browser = subprocess.Popen(["/browser/firefox", "-no-remote", "-profile", str(profile),
                                    f"http://127.0.0.1:{server.server_port}/index.html"])
        try:
            deadline = time.monotonic() + 75
            while time.monotonic() < deadline and browser.poll() is None and not Handler.passed:
                server.handle_request()
        finally:
            browser.kill()
            browser.wait()
    finally:
        display.kill()
        display.wait()
print("Fixture callback observed" if Handler.passed else "Fixture callback unavailable")
raise SystemExit(0 if Handler.passed else 18)
