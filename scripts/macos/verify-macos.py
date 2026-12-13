"""在 macOS 验证发布包、只读 CLI 查询及终端内启动。

TUI 验收使用临时目录中的隔离配置、--data-dir 与 HOME：关闭系统代理、跳过根证书安装、
下载目录与证书目录都落在临时目录内，不修改用户的系统代理或证书信任库。
"""

import argparse
import json
import os
import pathlib
import plistlib
import re
import select
import socket
import struct
import subprocess
import tempfile
import sys
import time
import zipfile


def free_tcp_port():
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def write_isolated_config(data_dir, downloads_dir):
    """写入隔离测试 config.json，返回配置路径。

    启动即发现会自动启动本地代理；必须关闭系统代理与根证书安装，
    并把下载目录放到临时目录，避免验收脚本触碰用户系统设置。
    """
    data_path = pathlib.Path(data_dir)
    data_path.mkdir(parents=True, exist_ok=True)
    downloads_path = pathlib.Path(downloads_dir)
    config = data_path / "config.json"
    payload = {
        "version": 2,
        "ui": {
            "appearance": "system",
        },
        "download": {
            "dir": str(downloads_path),
            "ffmpeg": "",
            "segment_concurrency": 6,
            "segment_retries": 3,
            "keep_segments": False,
            "mode": "auto",
        },
        "capture": {
            "show_unattributed": False,
        },
        "proxy": {
            "system": False,
            "hostname": "127.0.0.1",
            "port": free_tcp_port(),
            "skip_install_root_cert": True,
            "upstream_proxy": "",
        },
        "target": {
            "app_id": "",
        },
        "cert": {
            "file": "",
            "key": "",
        },
    }
    config.write_text(json.dumps(payload, indent=2) + "\n", encoding="utf-8")
    return config


def startup_diagnostics(output, data_dir):
    log = pathlib.Path(data_dir) / "logs" / "app.log"
    text = output.decode("utf-8", errors="replace")[-4000:]
    if log.is_file():
        text += "\n隔离运行日志:\n" + log.read_text(encoding="utf-8", errors="replace")[-4000:]
    return text


def wait_for_tui_exit(process, master, output, timeout=15):
    # Keep draining the PTY while the renderer finishes; waiting alone can fill its buffer.
    deadline = time.monotonic() + timeout
    while process.poll() is None and time.monotonic() < deadline:
        if select.select([master], [], [], 0.2)[0]:
            try:
                chunk = os.read(master, 65536)
            except OSError:
                break
            if not chunk:
                break
            output.extend(chunk)
    return process.wait(timeout=max(0.1, deadline - time.monotonic()))


def check_cli_readonly(executable, cwd, version, home):
    env = dict(os.environ, HOME=str(home))
    env.pop("WX_MINI_VIDEO_DEBUG", None)
    for flag in ("--version", "-v"):
        out = subprocess.check_output([str(executable), flag], cwd=cwd, env=env, text=True, timeout=15).strip()
        assert out == f"wx-mini-video {version}", f"{flag} 输出异常: {out!r}"
    paths_out = subprocess.check_output([str(executable), "--paths"], cwd=cwd, env=env, text=True, timeout=15)
    assert str(pathlib.Path(home) / ".wx-mini-video") in paths_out, paths_out
    assert not (pathlib.Path(home) / ".wx-mini-video").exists(), "只读查询不得创建 ~/.wx-mini-video"
    custom = pathlib.Path(cwd) / "readonly-query-dir"
    custom_out = subprocess.check_output(
        [str(executable), "--data-dir", str(custom), "--paths"], cwd=cwd, env=env, text=True, timeout=15,
    )
    assert str(custom) in custom_out, custom_out
    assert not custom.exists(), "--data-dir --paths 不得创建数据目录"


def check_tui(executable, cwd, data_dir, downloads, home):
    import fcntl
    import pty
    import termios
    master, slave = pty.openpty()
    process = None
    output = bytearray()
    try:
        fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 30, 120, 0, 0))
        env = dict(
            os.environ,
            TERM="xterm-256color",
            WX_MINI_VIDEO_MAC_TUI="1",
            HOME=str(home),
        )
        env.pop("WX_MINI_VIDEO_DEBUG", None)
        process = subprocess.Popen(
            [str(executable), "--data-dir", str(data_dir)], cwd=cwd, env=env,
            stdin=slave, stdout=slave, stderr=slave,
        )
        deadline = time.monotonic() + 30
        while time.monotonic() < deadline:
            if select.select([master], [], [], 0.2)[0]:
                try:
                    chunk = os.read(master, 65536)
                except OSError:
                    break
                if not chunk:
                    break
                output.extend(chunk)
            text = output.decode("utf-8", errors="replace")
            if "代理启动失败" in text:
                raise AssertionError("隔离配置下代理启动失败:\n" + startup_diagnostics(output, data_dir))
            if "代理运行中" in text:
                break
            if process.poll() is not None:
                break
        text = output.decode("utf-8", errors="replace")
        assert "AppID" in text, text
        assert "代理运行中" in text, "启动即发现未进入代理运行状态:\n" + startup_diagnostics(output, data_dir)
        # 指定 --data-dir 时证书与日志必须生成在指定数据目录内，且不得创建 ~/.wx-mini-video。
        certificates = pathlib.Path(data_dir) / "certificates"
        assert certificates.is_dir(), f"证书目录未落在 --data-dir: {certificates}"
        assert (certificates / "root-ca.pem").is_file(), f"root-ca.pem 未落在 --data-dir: {certificates}"
        assert (pathlib.Path(data_dir) / "logs" / "app.log").is_file(), "app.log 未生成在 --data-dir/logs/"
        assert not (pathlib.Path(home) / ".wx-mini-video").exists(), "指定 --data-dir 不得创建 ~/.wx-mini-video"
        assert downloads.is_dir(), f"隔离下载目录未创建: {downloads}"
        os.write(master, b"\x1b")
        assert wait_for_tui_exit(process, master, output) == 0, startup_diagnostics(output, data_dir)
    finally:
        if process is not None and process.poll() is None:
            process.kill()
            process.wait()
        os.close(master)
        os.close(slave)


def assert_thin_mach_o(binary, cpu, label):
    magic, actual_cpu = struct.unpack_from("<II", binary)
    assert magic == 0xFEEDFACF, f"{label} 不是 64 位 Mach-O（可能被改成通用包）"
    assert actual_cpu == cpu, f"{label} cputype = {actual_cpu:#x}，期望 {cpu:#x}"


def package_version(root):
    source = (root / "main.go").read_text(encoding="utf-8")
    match = re.search(r'^var[ \t]+AppVer[ \t]*=[ \t]*"v([0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.]+)?)"', source, re.MULTILINE)
    if not match:
        raise ValueError("未能从 main.go 读取 AppVer")
    return match[1]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--work-dir", type=pathlib.Path, help="Directory containing the staged ZIP and thin binaries")
    parser.add_argument("--archive", type=pathlib.Path, help="Check a finished ZIP outside the default dist/")
    parser.add_argument("--package-only", action="store_true")
    parser.add_argument("--print-archive-name", action="store_true")
    args = parser.parse_args()
    root = pathlib.Path.cwd()
    version = package_version(root)
    artifact_dir = args.work_dir or root / "dist"
    archive = args.archive or artifact_dir / f"wx-mini-video-{version}-macos-universal-unsigned.zip"
    if args.print_archive_name:
        print(archive.name)
        return
    executable_name = "wx-mini-video.app/Contents/MacOS/wx-mini-video"
    bundle_icon_bytes = (root / "assets/icons/logo.icns").read_bytes()
    ffmpeg_arches = (("amd64", 0x01000007), ("arm64", 0x0100000C))
    selfbuilt = os.environ.get("WXMV_FFMPEG_DIR")
    expected_license = (
        (pathlib.Path(selfbuilt) / "LICENSE.txt").read_bytes() if selfbuilt
        else (root / "assets/licenses/GPLv3.txt").read_bytes()
    )
    expected = {
        "README.md", "THIRD-PARTY-NOTICES.md",
        "wx-mini-video.app/Contents/Info.plist", executable_name,
        "wx-mini-video.app/Contents/Resources/logo.icns",
        "ffmpeg/ffmpeg-amd64", "ffmpeg/ffmpeg-arm64", "ffmpeg/LICENSE.txt",
    }
    with zipfile.ZipFile(archive) as package:
        assert len(package.infolist()) == len(expected), package.namelist()
        assert set(package.namelist()) == expected, package.namelist()
        assert "data/" not in package.namelist(), "发布包不得包含 data/ 目录"
        assert package.read("README.md") == (root / "docs/macos-usage.md").read_bytes()
        assert package.read("ffmpeg/LICENSE.txt") == expected_license
        assert package.read("THIRD-PARTY-NOTICES.md") == (root / "THIRD-PARTY-NOTICES.md").read_bytes()
        assert (package.getinfo(executable_name).external_attr >> 16) & 0o777 == 0o755
        bundle_icon = "wx-mini-video.app/Contents/Resources/logo.icns"
        assert package.read(bundle_icon) == bundle_icon_bytes
        plist = plistlib.loads(package.read("wx-mini-video.app/Contents/Info.plist"))
        assert plist["CFBundleShortVersionString"] == plist["CFBundleVersion"] == version
        assert plist["LSMinimumSystemVersion"] == "13.0"
        assert plist["CFBundleIconFile"] == "logo"
        assert plist["CFBundleIconName"] == "logo"
        binary = package.read(executable_name)
        assert struct.unpack_from(">II", binary) == (0xCAFEBABE, 2)
        commit = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
        dirty = bool(subprocess.check_output(["git", "status", "--porcelain"]))
        if os.environ.get("GITHUB_ACTIONS") == "true":
            assert not dirty, "CI 构建需要干净的工作区"
        modified = str(dirty).lower()
        with tempfile.TemporaryDirectory(prefix="wx-mini-video-slices-") as slices:
            for index, (arch, cpu) in enumerate(ffmpeg_arches):
                actual_cpu, _, offset, size, align = struct.unpack_from(">IIIII", binary, 8 + 20 * index)
                assert actual_cpu == cpu and align == 14 and offset % (1 << align) == 0
                data = binary[offset:offset + size]
                if args.work_dir:
                    thin = args.work_dir / ("wx-mini-video-darwin-" + arch)
                    assert data == thin.read_bytes()
                else:
                    thin = pathlib.Path(slices) / arch
                    thin.write_bytes(data)
                metadata = subprocess.check_output(["go", "version", "-m", str(thin)], text=True)
                assert f"vcs.revision={commit}" in metadata and f"vcs.modified={modified}" in metadata
        # 随包 ffmpeg 必须是两份原始单架构 Mach-O，逐字节等于已校验的固定 ZIP 内容。
        for arch, cpu in ffmpeg_arches:
            name = "ffmpeg/ffmpeg-" + arch
            ffmpeg_binary = package.read(name)
            assert (package.getinfo(name).external_attr >> 16) & 0o777 == 0o755, name
            assert_thin_mach_o(ffmpeg_binary, cpu, name)
            if selfbuilt:
                assert ffmpeg_binary == (pathlib.Path(selfbuilt) / ("ffmpeg-" + arch)).read_bytes(), f"{name} 与预构建文件不一致"
            else:
                cached = root / f".build/ffmpeg-cache/martin-riedl-9.0.2-{arch}.zip"
                with zipfile.ZipFile(cached) as source:
                    assert ffmpeg_binary == source.read("ffmpeg"), f"{name} 与固定构建不一致（不得 lipo）"
            assert len(ffmpeg_binary) > 10 * 1024 * 1024, name
        assert package.read("ffmpeg/ffmpeg-amd64") != package.read("ffmpeg/ffmpeg-arm64")
    # 在 --package-only 下也验证 TUI 验收用的隔离配置契约（关闭系统代理、
    # 跳过证书安装、独立下载目录），避免脚本改回会触碰用户系统设置的配置。
    with tempfile.TemporaryDirectory(prefix="wx-mini-video 配置 ") as directory:
        base = pathlib.Path(directory)
        downloads = base / "downloads"
        config = write_isolated_config(base / "data", downloads)
        parsed = json.loads(config.read_text(encoding="utf-8"))
        assert parsed["version"] == 2, "隔离配置 version 必须为 2"
        assert parsed["ui"]["appearance"] == "system", "隔离配置 ui.appearance 必须为 system"
        assert "appearance" not in parsed, "v2 配置不得保留顶层 appearance"
        assert parsed["proxy"]["system"] is False, "隔离配置必须关闭系统代理"
        assert parsed["proxy"]["skip_install_root_cert"] is True, "隔离配置必须跳过根证书安装"
        assert parsed["target"]["app_id"] == "", "隔离配置不得预填或自动确认目标"
        assert parsed["download"]["dir"] == str(downloads), "隔离配置的下载目录必须落在临时目录"
    if args.package_only:
        print("已通过 ZIP、双架构、随包 ffmpeg、许可、构建来源、应用图标与权限检查；隔离配置契约通过；未执行 macOS 原生启动")
        return
    with tempfile.TemporaryDirectory(prefix="wx-mini-video 测试 ") as directory:
        unpacked = pathlib.Path(directory) / "发布包"
        subprocess.run(["/usr/bin/ditto", "-x", "-k", str(archive), str(unpacked)], check=True)
        executable = unpacked / executable_name
        assert not (unpacked / "data").exists(), "发布包解压后不得包含 data/ 目录"
        assert executable.stat().st_mode & 0o777 == 0o755
        subprocess.run(["/usr/bin/lipo", str(executable), "-verify_arch", "x86_64", "arm64"], check=True)
        subprocess.run(["/usr/bin/plutil", "-lint", str(unpacked / "wx-mini-video.app/Contents/Info.plist")], check=True)
        assert (unpacked / "wx-mini-video.app/Contents/Resources/logo.icns").read_bytes() == bundle_icon_bytes
        for arch, lipo_arch in (("amd64", "x86_64"), ("arm64", "arm64")):
            ffmpeg_path = unpacked / f"ffmpeg/ffmpeg-{arch}"
            assert ffmpeg_path.stat().st_mode & 0o777 == 0o755, ffmpeg_path
            subprocess.run(["/usr/bin/lipo", str(ffmpeg_path), "-verify_arch", lipo_arch], check=True)
        assert (unpacked / "ffmpeg/LICENSE.txt").read_bytes() == expected_license
        downloads = pathlib.Path(directory) / "isolated-downloads"
        data_dir = pathlib.Path(directory) / "isolated-data"
        home = pathlib.Path(directory) / "home"
        home.mkdir(parents=True, exist_ok=True)
        check_cli_readonly(executable, directory, version, home)
        write_isolated_config(data_dir, downloads)
        check_tui(executable, directory, data_dir, downloads, home)
        moved = unpacked.with_name("移动后的程序目录")
        unpacked.rename(moved)
        check_tui(moved / executable_name, directory, data_dir, downloads, home)
    print("已通过 ZIP、双架构、随包 ffmpeg、许可、构建来源、应用图标、权限、只读 CLI 查询、中文空格路径和移动程序目录后的 TUI 启动/退出检查（隔离配置，未修改系统代理或安装证书）")


if __name__ == "__main__":
    main()
