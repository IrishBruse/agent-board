#!/usr/bin/env python3
"""Capture README UI screenshots with mygo-automation.

Requires a graphical session, `just`, and `mygo-automation` on PATH.
Builds Agent Board with the e2e tag (automation plugin), launches it with
MYGO_AUTOMATION, drives three flows, then writes docs/screenshots/*.png.
"""

from __future__ import annotations

import os
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[1]
OUT_DIR = REPO_ROOT / "docs" / "screenshots"
TICKET_KEY = os.environ.get("AGENT_BOARD_SCREENSHOT_TICKET", "AGENT-4")
TICKET_TITLE = os.environ.get(
    "AGENT_BOARD_SCREENSHOT_TITLE", "Make a local board you can actually use"
)
APP_CWD = Path(os.environ.get("AGENT_BOARD_SCREENSHOT_ROOT", REPO_ROOT))
STARTUP_TIMEOUT = float(os.environ.get("AGENT_BOARD_SCREENSHOT_STARTUP_S", "90"))

REF_RE = re.compile(r"^(@e\d+)")


def die(msg: str, code: int = 1) -> None:
    print(f"error: {msg}", file=sys.stderr)
    raise SystemExit(code)


def require_tools() -> None:
    if not shutil.which("just"):
        die("just not found on PATH")
    if not shutil.which("mygo-automation"):
        die(
            "mygo-automation not found; install with "
            "go install github.com/egoist/mygo/plugins/automation/cmd/mygo-automation"
        )
    if sys.platform.startswith("linux") and not os.environ.get("DISPLAY"):
        die("DISPLAY is unset; screenshots need a running graphical session")


def ma(*args: str, check: bool = True) -> subprocess.CompletedProcess[str]:
    return subprocess.run(
        ["mygo-automation", *args],
        text=True,
        capture_output=True,
        check=check,
    )


def ma_ok(*args: str, check: bool = True) -> str:
    p = ma(*args, check=False)
    if check and p.returncode != 0:
        die(p.stderr.strip() or p.stdout.strip() or f"mygo-automation failed: {args}")
    return p.stdout


def snapshot_interactive() -> str:
    return ma_ok("snapshot", "-i")


def press_ref(ref: str) -> None:
    ma_ok("press", ref, "--settle")


def click_label(label: str) -> None:
    needle = label
    quoted = f'"{label}"'
    for line in snapshot_interactive().splitlines():
        if quoted not in line and needle not in line:
            continue
        m = REF_RE.match(line.strip())
        if not m:
            continue
        press_ref(m.group(1))
        return
    die(f"no control with label {label!r}; run mygo-automation snapshot -i to inspect")


def wait_text(text: str) -> None:
    ma_ok("wait", "--text", text)


def snapshot_has(text: str) -> bool:
    return text in ma_ok("snapshot")


def open_board_project() -> None:
    if snapshot_has("Open a project"):
        click_label("agent-board")
        wait_text("To Do")


def screenshot(path: Path) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    ma_ok("screenshot", str(path))


def socket_path(tmp: str) -> Path:
    runtime = os.environ.get("XDG_RUNTIME_DIR")
    if runtime:
        return Path(runtime) / "agent-board-screenshots.sock"
    return Path(tmp) / "agent-board-automation.sock"


def wait_socket(sock: Path, proc: subprocess.Popen[bytes], timeout: float) -> None:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            err = proc.stderr.read().decode() if proc.stderr else ""
            die(f"app exited with code {proc.returncode} before automation socket was ready\n{err}")
        if sock.is_socket():
            ma_ok("open", "--socket", str(sock))
            return
        time.sleep(0.2)
    die(f"timed out waiting for automation socket {sock}")


def main() -> None:
    require_tools()
    OUT_DIR.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="agent-board-screenshots-") as tmp:
        binary = Path(tmp) / "agent-board"
        build = subprocess.run(
            ["just", "build-screenshot", str(binary)],
            cwd=REPO_ROOT,
            text=True,
            capture_output=True,
        )
        if build.returncode != 0:
            die(build.stderr.strip() or build.stdout.strip() or "just build-screenshot failed")

        sock = socket_path(tmp)
        sock.unlink(missing_ok=True)
        env = os.environ.copy()
        env["MYGO_AUTOMATION"] = str(sock)

        app = subprocess.Popen(
            [str(binary)],
            cwd=APP_CWD,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
            env=env,
        )

        def cleanup() -> None:
            ma("close", check=False)
            if app.poll() is None:
                app.send_signal(signal.SIGTERM)
                try:
                    app.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    app.kill()
            sock.unlink(missing_ok=True)

        try:
            wait_socket(sock, app, STARTUP_TIMEOUT)
            open_board_project()

            screenshot(OUT_DIR / "board.png")

            ma_ok("press", f"key={TICKET_KEY}", "--settle")
            wait_text(TICKET_TITLE)
            screenshot(OUT_DIR / "ticket.png")
            click_label("Close")

            click_label("Push…")
            click_label("GitHub")
            wait_text("Repository")
            screenshot(OUT_DIR / "push.png")
        finally:
            cleanup()

    print(f"updated {OUT_DIR}/board.png, ticket.png, push.png")


if __name__ == "__main__":
    main()