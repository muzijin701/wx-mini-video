"""Smoke-test release archive installation, upgrade, and read-only CLI queries without starting the TUI."""
import argparse
import hashlib
import os
from pathlib import Path
import re
import subprocess
import tempfile
from zipfile import ZipFile


def digest(file):
    return hashlib.file_digest(file, "sha256").hexdigest()


def expected_version(repo: Path) -> str:
    source = (repo / "main.go").read_text(encoding="utf-8")
    match = re.search(r'^var[ \t]+AppVer[ \t]*=[ \t]*"v([0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.]+)?)"', source, re.MULTILINE)
    if not match:
        raise RuntimeError("Cannot read AppVer from main.go")
    return match.group(1)


def check_cli_queries(executable: Path, version: str, base_env: dict[str, str], root: Path) -> None:
    fresh_home = root / "fresh-home"
    fresh_home.mkdir(parents=True, exist_ok=True)
    cli_env = {**base_env, "HOME": str(fresh_home), "USERPROFILE": str(fresh_home)}

    for flag in ("--version", "-v"):
        res = subprocess.run([str(executable), flag], env=cli_env, capture_output=True, text=True, check=True, timeout=20)
        if res.stdout.strip() != f"wx-mini-video {version}":
            raise RuntimeError(f"Unexpected {flag} output: {res.stdout!r}")

    res = subprocess.run([str(executable), "--paths"], env=cli_env, capture_output=True, text=True, check=True, timeout=20)
    want_data = str(fresh_home / ".wx-mini-video")
    if want_data not in res.stdout:
        raise RuntimeError(f"--paths output missing default data dir {want_data!r}: {res.stdout!r}")
    if (fresh_home / ".wx-mini-video").exists():
        raise RuntimeError("Read-only CLI queries must not create ~/.wx-mini-video")

    custom_dir = root / "custom-readonly-data"
    res = subprocess.run(
        [str(executable), "--data-dir", str(custom_dir), "--paths"],
        env=cli_env, capture_output=True, text=True, check=True, timeout=20,
    )
    if str(custom_dir) not in res.stdout:
        raise RuntimeError(f"--data-dir --paths output missing {str(custom_dir)!r}: {res.stdout!r}")
    if custom_dir.exists():
        raise RuntimeError("--data-dir --paths must not create the target directory")


def check_install(archive: Path, platform: str) -> None:
    repo = Path(__file__).resolve().parents[2]
    version = expected_version(repo)
    binary = ("wx-mini-video.exe" if platform == "windows"
              else "wx-mini-video.app/Contents/MacOS/wx-mini-video")
    with ZipFile(archive) as package:
        if any(name == "data/" or name.startswith("data/") for name in package.namelist()):
            raise RuntimeError("Release archive must not contain data/")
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
                raise RuntimeError("Installed app must not contain data/")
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

        check_cli_queries(target / binary, version, env, root)

        # Simulate an old installed version without executing the app.
        (target / binary).write_bytes(b"previous version fixture")
        install()
        check_cli_queries(target / binary, version, env, root)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--platform", choices=("windows", "macos"), required=True)
    parser.add_argument("archive", type=Path)
    args = parser.parse_args()
    check_install(args.archive.resolve(strict=True), args.platform)
