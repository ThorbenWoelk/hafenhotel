"""Register this checkout as the logged-in user's macOS dashboard service."""
import os
import plistlib
import subprocess
import sys
from pathlib import Path

from build_standalone import build
from dashboard import STATE


def install() -> None:
    build()
    label = "local.hamburg-hallway"
    domain = f"gui/{os.getuid()}"
    plist = Path.home() / "Library/LaunchAgents" / (label + ".plist")
    plist.parent.mkdir(parents=True, exist_ok=True)
    STATE.mkdir(parents=True, exist_ok=True)
    config = dict(
        Label=label,
        ProgramArguments=[os.environ.get("DASHBOARD_PYTHON", sys.executable), str(Path(__file__).resolve().with_name("dashboard.py"))],
        RunAtLoad=True,
        KeepAlive=True,
        ThrottleInterval=30,
        StandardErrorPath=str(STATE / "service.log"),
    )
    temporary = plist.with_suffix(".tmp")
    temporary.write_bytes(plistlib.dumps(config))
    installed = subprocess.run(["launchctl", "print", f"{domain}/{label}"], capture_output=True)
    if installed.returncode == 0:
        subprocess.run(["launchctl", "bootout", f"{domain}/{label}"], check=True)
    temporary.replace(plist)
    subprocess.run(["launchctl", "bootstrap", domain, str(plist)], check=True)


if __name__ == "__main__":
    install()
