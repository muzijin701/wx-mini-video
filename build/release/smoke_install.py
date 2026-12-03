"""Smoke-test release archive installation and upgrade without starting the app."""
import argparse
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile
from zipfile import ZipFile


def digest(file):
    return hashlib.file_digest(file, "sha256").hexdigest()


def check_install(archive: Path, platform: str) -> None:
    repo = Path(__file__).resolve().parents[2]
    binary = ("wx-mini-video.exe" if platform == "windows"
              else "wx-mini-video.app/Contents/MacOS/wx-mini-video")
    with ZipFile(archive) as package:
        if "data/" not in package.namelist():
            raise RuntimeError("Portable archive must contain data/")
        with package.open(binary) as executable:
            expected_hash = digest(executable)

    with tempfile.TemporaryDirectory(prefix="wx-mini-video-upgrade-") as directory:
        root = Path(directory)
        home = root / "home"
        data = home / ".wx-mini-video"
        data.mkdir(parents=True)
        sentinel = data / "upgrade-sentinel"
        sentinel.write_bytes(b"must survive install and upgrade")
        target = root / "installed"
        bins = root / "bin"
        env = {
            **os.environ,
            "HOME": str(home),
            "USERPROFILE": str(home),
            "WX_MINI_VIDEO_ARCHIVE": str(archive),
            "WX_MINI_VIDEO_INSTALL_DIR": str(target),
            "WX_MINI_VIDEO_BIN_DIR": str(bins),
            "WX_MINI_VIDEO_NO_MODIFY_PATH": "1",
        }
        if platform == "windows":
            command = ["pwsh", "-NoProfile", "-File", str(repo / "install.ps1")]
        else:
            command = ["sh", str(repo / "install.sh")]

        def install():
            subprocess.run(command, env=env, check=True, timeout=180)
            if (target / "data").exists():
                raise RuntimeError("Installed app must not contain portable data/")
            if sentinel.read_bytes() != b"must survive install and upgrade":
                raise RuntimeError("Installer changed pre-existing user data")
            with (target / binary).open("rb") as executable:
                if digest(executable) != expected_hash:
                    raise RuntimeError("Installed binary differs from release archive")

        install()
        if platform == "windows":
            if not (target / "wxmv.cmd").is_file():
                raise RuntimeError("Windows command alias is missing")
            subprocess.run(["go", "version", "-m", str(target / binary)], check=True, timeout=20)
        else:
            for name in ("wx-mini-video", "wxmv"):
                if (bins / name).resolve(strict=True) != (target / binary).resolve():
                    raise RuntimeError(f"Launcher {name} points outside the install")
            if not os.access(target / binary, os.X_OK):
                raise RuntimeError("Installed macOS binary is not executable")

        # Simulate an old installed version without executing the app.
        (target / binary).write_bytes(b"previous version fixture")
        install()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--platform", choices=("windows", "macos"), required=True)
    parser.add_argument("archive", type=Path)
    args = parser.parse_args()
    check_install(args.archive.resolve(strict=True), args.platform)
