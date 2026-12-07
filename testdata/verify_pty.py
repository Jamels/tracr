"""Verify a real guided loop against an authorized loopback HTTP fixture (requires pexpect)."""

import io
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
        Path(temp, "survey.json").write_text(json.dumps({
            "version": 1, "name": "Loopback survey", "timeout_seconds": 5,
            "endpoints": [{"url": base + "/denied", "tests": ["http"]}],
        }))
        p = pexpect.spawn(binary, ["--no-color", "--ascii"], env=env, cwd=temp, encoding="utf-8", dimensions=(24, 80))
        try:
            expect_text(p, "\x1b[?1049h")
            expect_text(p, "Network survey")
            p.send("1")
            expect_text(p, "Planned checks")
            assert not Fixture.started.is_set(), "default survey started a request before confirmation"
            p.send("p")
            expect_text(p, "Profile")
            p.send("missing.survey.json\r")
            expect_text(p, "could not open survey profile")
            assert not Fixture.started.is_set(), "invalid profile started a request"
            p.sendcontrol("u")
            p.send("survey.json\r")
            expect_text(p, base + "/denied")
            expect_text(p, "Run checks")
            assert not Fixture.started.is_set(), "survey contacted fixture before confirmation"
            p.send("\r")
            expect_text(p, "explicitly denied")
            p.send("\r")
            expect_text(p, "Evidence / http")
            expect_text(p, "HTTP 403")
            p.send("\x1b")
            expect_text(p, "Repeat")
            p.send("r")
            expect_text(p, "Planned checks (1)")
            p.send("\x1b")
            expect_text(p, "Export")
            p.send("e2")
            expect_text(p, "Exported")
            survey = json.loads(next(Path(temp).glob("tracr-*.json")).read_text())
            assert survey["targets"] == ["Endpoint 01"]
            assert survey["probes"][0]["survey_outcome"] == "explicitly denied"
            p.send("0")
            expect_text(p, "Network survey")
            Fixture.started.clear()
            p.send("\x1b[B\r")
            expect_text(p, "Target")
            p.sendcontrol("u")
            p.send(base + "/denied\r")
            expect_text(p, "Run checks")
            assert not Fixture.started.is_set(), "fixture contacted before scope confirmation"
            p.send("\r")
            result_markers = ["COMPLETE", "DENIED 403"]
            result_markers.pop(p.expect_exact(result_markers, timeout=6))
            expect_text(p, result_markers[0])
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
            p.sendcontrol("u")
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
        assert len(rows) == 3 and rows[0]["Partial"] and not rows[1]["Partial"] and not rows[2]["Partial"]
        assert re.fullmatch(r"[0-9a-f]{24}", rows[0]["ID"])
        p = pexpect.spawn(binary, ["--no-color", "--ascii"], env=env, cwd=temp, encoding="utf-8", dimensions=(30, 100))
        try:
            expect_text(p, "Network survey")
            p.send("6")
            expect_text(p, "Network")
            p.send("n")
            expect_text(p, "Name network")
            p.send("Loopback lab\r")
            expect_text(p, "Saved reports")
            expect_text(p, "Loopback lab")
            p.sendcontrol("c")
            expect_text(p, "\x1b[?1049l")
            p.expect(pexpect.EOF)
        finally:
            p.close(force=True)
        saved = json.loads(subprocess.check_output([binary, "export", rows[0]["ID"], "--format", "json"], env=env, cwd=temp))
        assert "network" not in saved and "friendly_network" not in saved
        print("PASS: alternate-screen entry/restore, arrow and number navigation, scope gate, live DNS/TCP/HTTP 403, evidence, Markdown, resize, cancel, Ctrl+C and persisted partial.")
        print("PASS: survey profile scope gate, live HTTP denial, row evidence, repeat scope and redacted JSON.")
        print("PASS: invalid profile stays in terminal; restarted Saved reports allows a local network name without exporting it.")


def verify_quic_terminal_warning(binary):
    with tempfile.TemporaryDirectory() as temp:
        Path(temp, "survey.json").write_text(json.dumps({
            "version": 1, "name": "Loopback QUIC", "timeout_seconds": 1,
            "endpoints": [{"url": "https://127.0.0.1", "tests": ["http3"]}],
        }))
        env = dict(os.environ, TERM="xterm-256color", NO_COLOR="1", XDG_DATA_HOME=temp,
                   QUIC_GO_DISABLE_RECEIVE_BUFFER_WARNING="false")
        transcript = io.StringIO()
        p = pexpect.spawn(binary, ["--no-color", "--ascii"], env=env, cwd=temp, encoding="utf-8")
        p.logfile_read = transcript
        try:
            expect_text(p, "Network survey")
            p.send("1p")
            expect_text(p, "Profile")
            p.send("survey.json\r")
            expect_text(p, "Run checks")
            p.send("\r")
            expect_text(p, "COMPLETE")
            p.send("00")
            p.expect(pexpect.EOF)
        finally:
            p.close(force=True)
        assert "quic-go/wiki/UDP-Buffer-Sizes" not in transcript.getvalue(), "quic-go warning leaked into the terminal"
        print("PASS: QUIC socket buffer warnings do not overwrite the survey TUI.")


if __name__ == "__main__":
    binary = str(Path(sys.argv[1]).resolve())
    run(binary)
    verify_quic_terminal_warning(binary)
