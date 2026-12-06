"""wx-mini-video GitHub Actions 发布辅助工具（前置校验、基线自建 ffmpeg/源码搬运与校验和）。"""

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

TAG_RE = re.compile(r"^v[0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.]+)?$")
APP_VER_RE = re.compile(r'^var[ \t]+AppVer[ \t]*=[ \t]*"([^"]+)"', re.MULTILINE)
HEX64_RE = re.compile(r"^[0-9a-f]{64}$")

BASELINE_PATH = pathlib.Path("scripts/ffmpeg/release-ffmpeg-baseline.json")
SOURCES_PATH = pathlib.Path("scripts/ffmpeg/ffmpeg-corresponding-sources.json")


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


def archive_names(tag: str) -> tuple[str, str]:
    version = _validate_tag(tag).removeprefix("v")
    return (
        f"wx-mini-video-{version}-windows-x86_64.zip",
        f"wx-mini-video-{version}-macos-universal-unsigned.zip",
    )


def run_guard(root: pathlib.Path, tag: str) -> None:
    tag = _validate_tag(tag)
    baseline = _load_json(root / BASELINE_PATH)
    repo = str(baseline["repository"])
    release_url = rf"(?i:https://github\.com/{re.escape(repo)})/releases"

    main_go = (root / "main.go").read_text(encoding="utf-8")
    ver_match = APP_VER_RE.search(main_go)
    if not ver_match:
        raise ValueError("未能在 main.go 中找到 var AppVer")
    if ver_match.group(1) != tag:
        raise ValueError(f"main.go AppVer={ver_match.group(1)!r} 与发布标签 {tag!r} 不一致")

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
        if not re.fullmatch(rf"{release_url}/download/{re.escape(tag)}/{re.escape(filename)}", url):
            raise ValueError(f"{platform} source_url={url!r} 未指向当前标签 {tag}")

    windows_zip, macos_zip = archive_names(tag)
    latest_link = re.compile(rf"\({release_url}/latest\)")
    zip_link = re.compile(rf"\({release_url}/download/([^/\s)]+/[^/\s)]+\.zip)\)")
    doc_checks = (
        ("README.md", (windows_zip, macos_zip)),
        ("README.en.md", (windows_zip, macos_zip)),
        ("docs/macos-usage.md", (macos_zip,)),
        ("docs/macos-usage.en.md", (macos_zip,)),
    )
    for rel_path, assets in doc_checks:
        content = (root / rel_path).read_text(encoding="utf-8")
        direct_links = set(zip_link.findall(content))
        expected_links = {f"{tag}/{asset}" for asset in assets}
        if direct_links != expected_links and (direct_links or not latest_link.search(content)):
            raise ValueError(f"{rel_path} 中需要最新 Release 链接或 {tag} 的完整包下载链接")

    extract_release_notes(root, tag)
    print(f"Guard 校验通过: {tag}")


def extract_changelog_section(path: pathlib.Path, tag: str) -> str:
    tag = _validate_tag(tag)
    if not path.is_file():
        raise ValueError(f"缺少变更日志: {path}")
    text = path.read_text(encoding="utf-8")
    pattern = re.compile(rf"^##[ \t]+{re.escape(tag)}(?:[ \t]+\([^)]+\))?[ \t]*$", re.MULTILINE)
    matches = list(pattern.finditer(text))
    if len(matches) != 1:
        raise ValueError(f"{path.name} 中必须恰好包含一个 {tag} 版本章节（当前找到 {len(matches)} 个）")
    start = matches[0].end()
    next_heading = re.search(r"^##[ \t]+", text[start:], re.MULTILINE)
    end = start + next_heading.start() if next_heading else len(text)
    body = text[start:end].strip()
    if not body:
        raise ValueError(f"{path.name} 中 {tag} 章节内容为空")
    return body


def extract_release_notes(root: pathlib.Path, tag: str) -> str:
    zh = extract_changelog_section(root / "CHANGELOG.md", tag)
    en = extract_changelog_section(root / "CHANGELOG.en.md", tag)
    return f"## 更新内容\n\n{zh}\n\n---\n\n## What's Changed\n\n{en}\n"


def run_extract_notes(root: pathlib.Path, tag: str, out: pathlib.Path | None = None) -> str:
    notes = extract_release_notes(root, tag)
    if out is not None:
        out.write_text(notes, encoding="utf-8", newline="\n")
        print(f"已生成发布说明: {out}")
    else:
        sys.stdout.write(notes)
    return notes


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


def run_write_sha256sums(directory: pathlib.Path, tag: str) -> pathlib.Path:
    expected_names = sorted([
        *archive_names(tag),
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
    p_sums.add_argument("--tag", required=True)

    p_notes = sub.add_parser("extract-notes")
    p_notes.add_argument("--root", type=pathlib.Path, default=pathlib.Path.cwd())
    p_notes.add_argument("--tag", required=True)
    p_notes.add_argument("--out", type=pathlib.Path, default=None)

    args = parser.parse_args(argv)
    try:
        if args.command == "guard":
            run_guard(args.root, args.tag)
        elif args.command == "fetch-ffmpeg":
            run_fetch_ffmpeg(args.root, args.platform, args.out_dir, args.archive_file)
        elif args.command == "fetch-sources":
            run_fetch_sources(args.root, args.out_dir, args.source_dir)
        elif args.command == "write-sha256sums":
            run_write_sha256sums(args.dir, args.tag)
        elif args.command == "extract-notes":
            run_extract_notes(args.root, args.tag, args.out)
    except (ValueError, OSError, KeyError, zipfile.BadZipFile) as exc:
        print(f"错误: {exc}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
