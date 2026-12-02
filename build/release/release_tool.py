"""wx-mini-video GitHub Actions 发布辅助工具（前置校验、基线自建 ffmpeg/源码搬运、校验和与中文说明渲染）。"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import pathlib
import re
import shutil
import sys
import tempfile
import urllib.parse
import urllib.request
import zipfile

TAG_RE = re.compile(r"^v\d+\.\d+\.\d+(?:[-.][0-9A-Za-z.]+)?$")
APP_VER_RE = re.compile(r'^var\s+AppVer\s*=\s*"([^"]+)"', re.MULTILINE)
HEADING_RE = re.compile(r"^##\s+(v\d+\.\d+\.\d+(?:[-.][0-9A-Za-z.]+)?)\b", re.MULTILINE)
HEX64_RE = re.compile(r"^[0-9a-f]{64}$")

WINDOWS_ZIP = "wx-mini-video-windows-amd64.zip"
MACOS_ZIP = "wx-mini-video-macos-universal-unsigned.zip"
BASELINE_PATH = pathlib.Path("build/ffmpeg/release-ffmpeg-baseline.json")
SOURCES_PATH = pathlib.Path("build/ffmpeg/ffmpeg-corresponding-sources.json")


class _HTTPSOnlyRedirectHandler(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        if urllib.parse.urlsplit(newurl).scheme != "https":
            raise ValueError(f"拒绝降级为非 HTTPS 下载地址: {newurl}")
        return super().redirect_request(req, fp, code, msg, headers, newurl)


def _download_https(url: str, dest: pathlib.Path) -> str:
    if urllib.parse.urlsplit(url).scheme != "https":
        raise ValueError(f"仅允许 HTTPS 下载地址: {url}")
    opener = urllib.request.build_opener(_HTTPSOnlyRedirectHandler())
    request = urllib.request.Request(url, headers={"User-Agent": "wx-mini-video-release-tool"})
    hasher = hashlib.sha256()
    tmp = dest.with_name(f".{dest.name}.part")
    try:
        with opener.open(request, timeout=300) as response:
            if urllib.parse.urlsplit(response.url).scheme != "https":
                raise ValueError(f"响应重定向到了非 HTTPS 地址: {response.url}")
            with tmp.open("wb") as handle:
                while chunk := response.read(1024 * 1024):
                    hasher.update(chunk)
                    handle.write(chunk)
        os.replace(tmp, dest)
    except BaseException:
        tmp.unlink(missing_ok=True)
        raise
    return hasher.hexdigest()


def _sha256_file(path: pathlib.Path) -> str:
    hasher = hashlib.sha256()
    with path.open("rb") as handle:
        while chunk := handle.read(1024 * 1024):
            hasher.update(chunk)
    return hasher.hexdigest()


def _load_json(path: pathlib.Path) -> dict:
    return json.loads(path.read_text(encoding="utf-8"))


def _validate_tag(tag: str) -> str:
    cleaned = tag.strip()
    if not TAG_RE.fullmatch(cleaned):
        raise ValueError(f"发布标签格式非法: {tag!r}（期望如 v0.3.1）")
    return cleaned


def extract_changelog_section(changelog_text: str, tag: str) -> tuple[str, str | None]:
    """抽取 CHANGELOG.md 中 `## <tag>` 的正文内容与相邻上一版本号。"""
    matches = list(HEADING_RE.finditer(changelog_text))
    for index, match in enumerate(matches):
        if match.group(1) != tag:
            continue
        start = match.end()
        line_end = changelog_text.find("\n", start)
        body_start = len(changelog_text) if line_end == -1 else line_end + 1
        body_end = matches[index + 1].start() if index + 1 < len(matches) else len(changelog_text)
        body = changelog_text[body_start:body_end].strip()
        prev_tag = matches[index + 1].group(1) if index + 1 < len(matches) else None
        return body, prev_tag
    raise ValueError(f"CHANGELOG.md 中缺少 '## {tag}' 章节")


def _release_download_regex(repo: str, tag: str, asset_name: str) -> re.Pattern[str]:
    return re.compile(
        rf"https://github\.com/{re.escape(repo)}/releases/download/{re.escape(tag)}/{re.escape(asset_name)}(?![0-9A-Za-z._-])",
        re.IGNORECASE,
    )


def run_guard(root: pathlib.Path, tag: str) -> None:
    tag = _validate_tag(tag)
    baseline = _load_json(root / BASELINE_PATH)
    repo = str(baseline["repository"])

    main_go = (root / "main.go").read_text(encoding="utf-8")
    ver_match = APP_VER_RE.search(main_go)
    if not ver_match:
        raise ValueError("未能在 main.go 中找到 var AppVer")
    if ver_match.group(1) != tag:
        raise ValueError(f"main.go AppVer={ver_match.group(1)!r} 与发布标签 {tag!r} 不一致")

    changelog_text = (root / "CHANGELOG.md").read_text(encoding="utf-8")
    body, _ = extract_changelog_section(changelog_text, tag)
    if not body:
        raise ValueError(f"CHANGELOG.md 中 '## {tag}' 章节正文为空")

    sources = _load_json(root / SOURCES_PATH)
    expected_platforms = set(baseline["corresponding_sources"].keys())
    if set(sources.keys()) != expected_platforms:
        raise ValueError("ffmpeg-corresponding-sources.json 平台集合不完整")
    for platform, filename in baseline["corresponding_sources"].items():
        record = sources[platform]
        if record.get("reviewed") is not True:
            raise ValueError(f"{platform} 对应源码 reviewed 不为 true")
        if not HEX64_RE.fullmatch(record.get("source_sha256") or ""):
            raise ValueError(f"{platform} source_sha256 格式无效")
        if not HEX64_RE.fullmatch(record.get("binary_archive_sha256") or ""):
            raise ValueError(f"{platform} binary_archive_sha256 格式无效")
        url = str(record.get("source_url") or "")
        if not _release_download_regex(repo, tag, filename).fullmatch(url):
            raise ValueError(f"{platform} source_url={url!r} 未指向当前标签 {tag}")

    doc_checks = (
        ("README.md", (WINDOWS_ZIP, MACOS_ZIP)),
        ("README.en.md", (WINDOWS_ZIP, MACOS_ZIP)),
        ("docs/macos-usage.md", (MACOS_ZIP,)),
    )
    for rel_path, assets in doc_checks:
        content = (root / rel_path).read_text(encoding="utf-8")
        for asset in assets:
            if not _release_download_regex(repo, tag, asset).search(content):
                raise ValueError(f"{rel_path} 中的下载链接未更新为 {tag}/{asset}")

    print(f"Guard 校验通过: {tag}")


def run_fetch_ffmpeg(root: pathlib.Path, platform: str, out_dir: pathlib.Path, archive_file: pathlib.Path | None = None) -> None:
    baseline = _load_json(root / BASELINE_PATH)
    if platform not in ("windows", "macos"):
        raise ValueError(f"不支持的平台: {platform}")
    spec = baseline[platform]
    out_dir.mkdir(parents=True, exist_ok=True)

    with tempfile.TemporaryDirectory(prefix="wxmv-baseline-ffmpeg-") as tmp_dir:
        if archive_file is not None:
            archive_path = archive_file
        else:
            archive_path = pathlib.Path(tmp_dir) / spec["archive"]
            url = f"https://github.com/{baseline['repository']}/releases/download/{baseline['baseline_tag']}/{spec['archive']}"
            print(f"从基线 {baseline['baseline_tag']} 拉取 {spec['archive']}...")
            _download_https(url, archive_path)

        with zipfile.ZipFile(archive_path) as zf:
            for arcname, meta in spec["files"].items():
                expected_sha = str(meta["sha256"]).lower()
                if not HEX64_RE.fullmatch(expected_sha):
                    raise ValueError(f"基线 SHA-256 格式无效: {arcname}")
                info = zf.getinfo(arcname)
                if info.is_dir():
                    raise ValueError(f"基线条目是目录而非文件: {arcname}")
                target = out_dir / meta["output"]
                tmp_out = out_dir / f".{meta['output']}.part"
                hasher = hashlib.sha256()
                try:
                    with zf.open(info, "r") as src, tmp_out.open("wb") as dst:
                        while chunk := src.read(1024 * 1024):
                            hasher.update(chunk)
                            dst.write(chunk)
                    actual_sha = hasher.hexdigest()
                    if actual_sha != expected_sha:
                        raise ValueError(f"{arcname} SHA-256 不匹配: 得到 {actual_sha}，期望 {expected_sha}")
                    if meta.get("executable") and os.name != "nt":
                        os.chmod(tmp_out, 0o755)
                    os.replace(tmp_out, target)
                except BaseException:
                    tmp_out.unlink(missing_ok=True)
                    raise
                print(f"已校验并写入 {target} ({actual_sha[:12]}...)")


def run_fetch_sources(root: pathlib.Path, out_dir: pathlib.Path, source_dir: pathlib.Path | None = None) -> None:
    baseline = _load_json(root / BASELINE_PATH)
    sources = _load_json(root / SOURCES_PATH)
    out_dir.mkdir(parents=True, exist_ok=True)

    for platform, filename in baseline["corresponding_sources"].items():
        expected_sha = str(sources[platform]["source_sha256"]).lower()
        dest = out_dir / filename
        if source_dir is not None:
            local_src = source_dir / filename
            actual_sha = _sha256_file(local_src)
            if actual_sha != expected_sha:
                raise ValueError(f"{filename} SHA-256 不匹配: 得到 {actual_sha}，期望 {expected_sha}")
            shutil.copyfile(local_src, dest)
        else:
            url = f"https://github.com/{baseline['repository']}/releases/download/{baseline['baseline_tag']}/{filename}"
            print(f"从基线 {baseline['baseline_tag']} 拉取 {filename}...")
            tmp = out_dir / f".{filename}.part"
            try:
                actual_sha = _download_https(url, tmp)
                if actual_sha != expected_sha:
                    raise ValueError(f"{filename} SHA-256 不匹配: 得到 {actual_sha}，期望 {expected_sha}")
                os.replace(tmp, dest)
            except BaseException:
                tmp.unlink(missing_ok=True)
                raise
        print(f"已校验对应源码 {dest.name} ({expected_sha[:12]}...)")


def run_write_sha256sums(directory: pathlib.Path) -> pathlib.Path:
    expected_names = sorted([
        WINDOWS_ZIP,
        MACOS_ZIP,
        "corresponding-source-windows-amd64.tar.gz",
        "corresponding-source-darwin-amd64.tar.gz",
        "corresponding-source-darwin-arm64.tar.gz",
    ])
    lines = []
    for name in expected_names:
        file_path = directory / name
        if not file_path.is_file():
            raise ValueError(f"缺少待校验发布文件: {file_path}")
        lines.append(f"{_sha256_file(file_path)}  {name}")
    sums_path = directory / "SHA256SUMS.txt"
    sums_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"已生成 {sums_path}")
    return sums_path


def run_render_notes(root: pathlib.Path, tag: str, repo: str, out_path: pathlib.Path, run_url: str = "") -> pathlib.Path:
    tag = _validate_tag(tag)
    changelog_text = (root / "CHANGELOG.md").read_text(encoding="utf-8")
    body, prev_tag = extract_changelog_section(changelog_text, tag)
    base_dl = f"https://github.com/{repo}/releases/download/{tag}"

    lines = [
        "## 本版更新",
        "",
        body,
        "",
        "## 下载与校验",
        "",
        "| 平台 | 完整包 |",
        "| --- | --- |",
        f"| Windows 64 位 | [Windows ZIP]({base_dl}/{WINDOWS_ZIP}) |",
        f"| macOS 13+ · Intel / Apple Silicon | [Mac 通用 ZIP（未签名测试包）]({base_dl}/{MACOS_ZIP}) |",
        "",
        f"请完整解压。Mac 上请将 `.app` 和随包 `ffmpeg/` 放在同一目录。完整包与对应源码的 SHA-256 见 [SHA256SUMS.txt]({base_dl}/SHA256SUMS.txt)。",
        "",
        "随包使用自建 FFmpeg 9.0.2（LGPLv3，静态链接 OpenSSL 3.5.9）。同页提供完整对应源码与构建记录：",
        "",
        f"- [Windows amd64 对应源码]({base_dl}/corresponding-source-windows-amd64.tar.gz)",
        f"- [macOS Intel 对应源码]({base_dl}/corresponding-source-darwin-amd64.tar.gz)",
        f"- [macOS Apple Silicon 对应源码]({base_dl}/corresponding-source-darwin-arm64.tar.gz)",
        "",
        "Windows 完整包与 macOS 通用 ZIP 均由 GitHub Actions 自动构建并通过包内容及原生测试校验；Mac 附件未签名、未公证。",
        "",
    ]
    footer = [
        f"[中文使用指南](https://github.com/{repo}/blob/{tag}/README.md)",
        f"[English guide](https://github.com/{repo}/blob/{tag}/README.en.md)",
        f"[Mac 使用说明](https://github.com/{repo}/blob/{tag}/docs/macos-usage.md)",
    ]
    if run_url:
        footer.append(f"[发布流水线]({run_url})")
    if prev_tag:
        footer.append(f"[完整变更](https://github.com/{repo}/compare/{prev_tag}...{tag})")
    lines.append(" · ".join(footer))
    out_path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"已生成 Release 说明: {out_path}")
    return out_path


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="wx-mini-video Release CI helper")
    sub = parser.add_subparsers(dest="command", required=True)

    p_guard = sub.add_parser("guard")
    p_guard.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    p_guard.add_argument("--tag", required=True)

    p_ffmpeg = sub.add_parser("fetch-ffmpeg")
    p_ffmpeg.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    p_ffmpeg.add_argument("--platform", required=True, choices=("windows", "macos"))
    p_ffmpeg.add_argument("--out-dir", type=pathlib.Path, required=True)
    p_ffmpeg.add_argument("--archive-file", type=pathlib.Path, default=None)

    p_sources = sub.add_parser("fetch-sources")
    p_sources.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    p_sources.add_argument("--out-dir", type=pathlib.Path, required=True)
    p_sources.add_argument("--source-dir", type=pathlib.Path, default=None)

    p_sums = sub.add_parser("write-sha256sums")
    p_sums.add_argument("--dir", type=pathlib.Path, required=True)

    p_notes = sub.add_parser("render-notes")
    p_notes.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    p_notes.add_argument("--tag", required=True)
    p_notes.add_argument("--repo", default="MuZiJin701/wx-mini-video")
    p_notes.add_argument("--run-url", default="")
    p_notes.add_argument("--out", type=pathlib.Path, required=True)

    args = parser.parse_args(argv)
    try:
        if args.command == "guard":
            run_guard(args.root, args.tag)
        elif args.command == "fetch-ffmpeg":
            run_fetch_ffmpeg(args.root, args.platform, args.out_dir, args.archive_file)
        elif args.command == "fetch-sources":
            run_fetch_sources(args.root, args.out_dir, args.source_dir)
        elif args.command == "write-sha256sums":
            run_write_sha256sums(args.dir)
        elif args.command == "render-notes":
            run_render_notes(args.root, args.tag, args.repo, args.out, args.run_url)
    except (ValueError, OSError, KeyError, zipfile.BadZipFile) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
