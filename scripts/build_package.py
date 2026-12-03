"""Build and verify one portable package before replacing the previous output."""

import argparse
import hashlib
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
from tempfile import TemporaryDirectory, mkdtemp

ROOT = Path(__file__).resolve().parents[1]
ARCHIVE = re.compile(
    r"wx-mini-video-[0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.]+)?-"
    r"(?:windows-x86_64|macos-universal-unsigned)\.zip"
)
SUMS = "SHA256SUMS.txt"
ICON_OBJECT = "wx-mini-video_windows_amd64.syso"


def check_existing_output(output: Path) -> bool:
    """Only generated, flat artifacts can be automatically replaced."""
    try:
        info = output.lstat()
    except FileNotFoundError:
        return False
    if not stat.S_ISDIR(info.st_mode) or getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT:
        raise ValueError(f"输出路径不是普通目录，未改动: {output}")
    for entry in output.iterdir():
        info = entry.lstat()
        if (
            not stat.S_ISREG(info.st_mode)
            or getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT
            or not (entry.name == SUMS or ARCHIVE.fullmatch(entry.name) or entry.name == "wx-mini-video-macos-universal.zip")
        ):
            raise ValueError(
                f"输出目录含非标准产物，未改动: {entry}。"
                "请先备份或迁走旧目录（包括便携 data/），或用 --output-dir 选择新目录。"
            )
    return True


def write_checksum(stage: Path, archive: Path) -> None:
    with archive.open("rb") as file:
        expected = hashlib.file_digest(file, "sha256").hexdigest()
    (stage / SUMS).write_text(f"{expected}  {archive.name}\n", encoding="ascii", newline="\n")
    with archive.open("rb") as file:
        if hashlib.file_digest(file, "sha256").hexdigest() != expected:
            raise ValueError(f"写入校验清单后 ZIP 有变动: {archive}")


def promote(stage: Path, output: Path) -> None:
    if not check_existing_output(output):
        stage.rename(output)
        return
    recovery = Path(mkdtemp(prefix=f".{output.name}.previous-", dir=output.parent))
    previous = recovery / output.name
    try:
        output.rename(previous)
    except BaseException:
        recovery.rmdir()
        raise
    try:
        stage.rename(output)
    except BaseException as error:
        try:
            previous.rename(output)
        except OSError as rollback_error:
            raise RuntimeError(f"恢复失败；旧产物保留在 {previous}") from rollback_error
        recovery.rmdir()
        raise error
    try:
        shutil.rmtree(recovery)
    except OSError as error:
        print(f"新产物已就位，旧备份未能清理: {recovery}: {error}", file=sys.stderr)


def build(platform: str, output: Path) -> None:
    output = output.absolute()
    if output.name in ("", ".", ".."):
        raise ValueError("请选择专用的构建产物目录")
    output = output.parent.resolve() / output.name
    output.parent.mkdir(parents=True, exist_ok=True)
    lock = output.parent / f".{output.name}.build-lock"
    lock.mkdir()
    try:
        check_existing_output(output)
        with TemporaryDirectory(prefix=f".{output.name}.stage-", dir=output.parent) as temp:
            work = Path(temp)
            final = work / "artifacts"
            final.mkdir()
            env = {**os.environ, "WXMV_PACKAGE_WORK": str(work)}
            if platform == "windows":
                icon = work / ICON_OBJECT
                subprocess.run(
                    ["go", "run", "./scripts/windows/genicon"],
                    cwd=ROOT, env={**env, "WXMV_ICON_OUT": str(icon)}, check=True,
                )
                # Go's Windows linker needs the real filename next to main.go.
                transient_icon = ROOT / ICON_OBJECT
                try:
                    handle = transient_icon.open("xb")
                except FileExistsError as error:
                    raise ValueError(f"已有资源文件，未覆盖: {transient_icon}") from error
                created_identity = os.fstat(handle.fileno())
                try:
                    with handle:
                        handle.write(icon.read_bytes())
                    subprocess.run(
                        ["cmd.exe", "/d", "/c", r"scripts\windows\build.bat", "windows"],
                        cwd=ROOT, env=env, check=True,
                    )
                finally:
                    if transient_icon.exists() and os.path.samestat(created_identity, transient_icon.lstat()):
                        transient_icon.unlink()
                native = True
            else:
                subprocess.run(["go", "run", "./scripts/macos"], cwd=ROOT, env=env, check=True)
                native = sys.platform == "darwin"
                verify = [sys.executable, "-B", "scripts/macos/verify-macos.py", "--work-dir", str(work)]
                if not native:
                    verify.append("--package-only")
                subprocess.run(verify, cwd=ROOT, env=env, check=True)
            (archive,) = list(work.glob("wx-mini-video-*.zip"))
            if not ARCHIVE.fullmatch(archive.name):
                raise ValueError(f"ZIP 名称无效: {archive.name}")
            if native:
                subprocess.run(
                    [sys.executable, "-B", "scripts/release/smoke_install.py", "--platform", platform, str(archive)],
                    cwd=ROOT, env=env, check=True,
                )
            archive = archive.rename(final / archive.name)
            write_checksum(final, archive)
            promote(final, output)
            print(f"已生成并验证: {output / archive.name}")
    finally:
        lock.rmdir()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("platform", choices=("windows", "macos"))
    parser.add_argument("--output-dir", type=Path, default=ROOT / "dist")
    args = parser.parse_args()
    if args.platform == "windows" and sys.platform != "win32":
        parser.error("Windows 包必须在 Windows 上构建")
    build(args.platform, args.output_dir)
