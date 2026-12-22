#!/usr/bin/env python3
"""Capture README UI screenshots with agent-browser.

Requires a graphical session, `just`, and `agent-browser` on PATH.
Builds Agent Board via `just build-screenshot`, launches it with remote
debugging, connects agent-browser, drives three flows, then writes
docs/screenshots/*.png.
"""

from __future__ import annotations

import os
import re
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[1]
OUT_DIR = REPO_ROOT / "docs" / "screenshots"
CDP_PORT = int(os.environ.get("AGENT_BOARD_SCREENSHOT_CDP_PORT", "9333"))
TICKET_KEY = os.environ.get("AGENT_BOARD_SCREENSHOT_TICKET", "SCRUM-8")
TICKET_TITLE = os.environ.get("AGENT_BOARD_SCREENSHOT_TITLE", "Add MCP")
APP_CWD = Path(os.environ.get("AGENT_BOARD_SCREENSHOT_ROOT", REPO_ROOT))
STARTUP_TIMEOUT = float(os.environ.get("AGENT_BOARD_SCREENSHOT_STARTUP_S", "90"))

REF_RE = re.compile(r"^(@e\d+)")


def die(msg: str, code: int = 1) -> None:
    print(f"error: {msg}", file=sys.stderr)
    raise SystemExit(code)


def require_tools() -> None:
    if not shutil.which("just"):
        die("just not found on PATH")
    if not shutil.which("agent-browser"):
        die(
            "agent-browser not found; install with "
            "npm i -g agent-browser && agent-browser install"
        )
    if sys.platform.startswith("linux") and not os.environ.get("DISPLAY"):
        die("DISPLAY is unset; screenshots need a running graphical session")


def ab(*args: str, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["agent-browser", *args],
        text=True,
        capture_output=True,
        check=check,
    )


def ab_ok(*args: str, check: bool = True) -> str:
    p = ab(*args, check=False)
    if check and p.returncode != 0:
        die(p.stderr.strip() or p.stdout.strip() or f"agent-browser failed: {args}")
    return p.stdout


def snapshot_interactive() -> str:
    return ab_ok("snapshot", "-i")


def click_label(label: str) -> None:
    needle = label
    quoted = f'"{label}"'
    for line in snapshot_interactive().splitlines():
        if quoted not in line and needle not in line:
            continue
        m = REF_RE.match(line.strip())
        if not m:
            continue
        ab_ok("click", m.group(1))
        ab_ok("wait", "300")
        return
    die(f"no control with label {label!r}; run snapshot -i to inspect")


def wait_text(text: str) -> None:
    ab_ok("wait", "--text", text)


def screenshot(path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    ab_ok("screenshot", str(path))


def port_open(port: int) -> bool:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.settimeout(0.2)
        return sock.connect_ex(("127.0.0.1", port)) == 0


def wait_cdp(port: int, proc: subprocess.Popen[bytes], timeout: float) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            die(f"app exited with code {proc.returncode} before CDP port was ready")
        if port_open(port):
            p = ab("connect", str(port), check=False)
            if p.returncode == 0:
                return
        time.sleep(0.2)
    die(f"timed out waiting for agent-browser connect on port {port}")


def main() -> None:
    require_tools()
    OUT_DIR.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="agent-board-screenshots-") as tmp:
        binary = Path(tmp) / "agent-board"
        build = subprocess.run(
            ["just", "build-screenshot", f"OUT={binary}"],
            cwd=REPO_ROOT,
            text=True,
            capture_output=True,
        )
        if build.returncode != 0:
            die(build.stderr.strip() or build.stdout.strip() or "just build-screenshot failed")

        app = subprocess.Popen(
            [str(binary), f"--remote-debugging-port={CDP_PORT}"],
            cwd=APP_CWD,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
        )

        def cleanup() -> None:
            if app.poll() is None:
                app.send_signal(signal.SIGTERM)
                try:
                    app.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    app.kill()

        try:
            wait_cdp(CDP_PORT, app, STARTUP_TIMEOUT)
            ab_ok("wait", "--load", "domcontentloaded")

            screenshot(OUT_DIR / "board.png")

            click_label(TICKET_KEY)
            wait_text(TICKET_TITLE)
            screenshot(OUT_DIR / "ticket.png")
            click_label("Close")

            click_label("Push…")
            click_label("GitHub")
            wait_text("Connect a remote")
            screenshot(OUT_DIR / "push.png")
        finally:
            cleanup()

    print(f"updated {OUT_DIR}/board.png, ticket.png, push.png")


if __name__ == "__main__":
    main()