"""Verify a real guided loop against an authorized loopback HTTP fixture (requires pexpect)."""

import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import pexpect


class Fixture(BaseHTTPRequestHandler):
    started = threading.Event()

    def do_HEAD(self):
        self.started.set()
        if self.path == "/slow":
            time.sleep(2)
        self.send_response(403 if self.path == "/denied" else 204)
        self.end_headers()

    def log_message(self, *_):
        pass


def expect_text(process, text):
    process.expect_exact(text, timeout=6)


def run(binary):
    with ThreadingHTTPServer(("127.0.0.1", 0), Fixture) as server, tempfile.TemporaryDirectory() as temp:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        env = dict(os.environ, TERM="xterm-256color", NO_COLOR="1", XDG_DATA_HOME=temp)
        base = f"http://localhost:{server.server_port}"
        p = pexpect.spawn(binary, ["--no-color", "--ascii"], env=env, cwd=temp, encoding="utf-8", dimensions=(24, 80))
        try:
            expect_text(p, "\x1b[?1049h")
            expect_text(p, "Diagnose network")
            p.send("\x1b[B\r")
            expect_text(p, "Target")
            p.send(base + "/denied\r")
            expect_text(p, "Run checks")
            assert not Fixture.started.is_set(), "fixture contacted before scope confirmation"
            p.send("\r")
            expect_text(p, "COMPLETE")
            expect_text(p, "DENIED 403")
            p.send("1")
            expect_text(p, "Evidence / DNS")
            p.send("\x1b[C" * 3)
            expect_text(p, "HTTP 403 Forbidden")
            p.send("\x1b")
            expect_text(p, "View evidence")
            p.send("21")
            expect_text(p, "Exported")
            report = next(Path(temp).glob("tracr-*.md")).read_text()
            assert "403" in report and "source is unconfirmed" in report and "localhost" not in report
            p.send("02")
            expect_text(p, "Target")
            p.send(base + "/slow\r")
            expect_text(p, "Run checks")
            Fixture.started.clear()
            p.send("\r")
            assert Fixture.started.wait(6), "fixture never received the slow request"
            p.setwinsize(30, 100)
            expect_text(p, "Waiting for HTTP")
            p.send("\x1b")
            expect_text(p, "PARTIAL")
            p.sendcontrol("c")
            expect_text(p, "\x1b[?1049l")
            p.expect(pexpect.EOF)
        finally:
            p.close(force=True)
        assert p.exitstatus == 0, p.exitstatus
        rows = json.loads(subprocess.check_output([binary, "sessions", "list"], env=env, cwd=temp))
        assert len(rows) == 2 and rows[0]["Partial"] and not rows[1]["Partial"]
        assert re.fullmatch(r"[0-9a-f]{24}", rows[0]["ID"])
        print("PASS: alternate-screen entry/restore, arrow and number navigation, scope gate, live DNS/TCP/HTTP 403, evidence, Markdown, resize, cancel, Ctrl+C and persisted partial.")


if __name__ == "__main__":
    run(str(Path(sys.argv[1]).resolve()))
