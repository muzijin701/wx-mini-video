import hashlib
import json
import pathlib
import tempfile
import unittest
import zipfile

from scripts.release import release_tool


def _sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def _create_repo_fixture(root: pathlib.Path, tag: str = "v0.3.1", *, app_ver: str | None = None,
                         source_tag: str | None = None,
                         readme_tag: str | None = None, macos_doc_tag: str | None = None,
                         macos_en_doc_tag: str | None = None) -> None:
    app_ver = app_ver or tag
    source_tag = source_tag or tag
    readme_tag = readme_tag or tag
    macos_doc_tag = macos_doc_tag or tag
    macos_en_doc_tag = macos_en_doc_tag or tag

    (root / "main.go").write_text(f'package main\n\nvar AppVer = "{app_ver}"\n', encoding="utf-8")
    release_url = "https://github.com/muzijin701/wx-mini-video/releases"
    version = tag.removeprefix("v")
    readme = (
        f"[Windows]({release_url}/download/{readme_tag}/wx-mini-video-{version}-windows-x86_64.zip)\n"
        f"[Mac]({release_url}/download/{readme_tag}/wx-mini-video-{version}-macos-universal-unsigned.zip)\n"
    )
    for name in ("README.md", "README.en.md"):
        (root / name).write_text(readme, encoding="utf-8")
    (root / "docs").mkdir(parents=True, exist_ok=True)
    (root / "docs/macos-usage.md").write_text(
        f"[Mac]({release_url}/download/{macos_doc_tag}/wx-mini-video-{version}-macos-universal-unsigned.zip)\n",
        encoding="utf-8",
    )
    (root / "docs/macos-usage.en.md").write_text(
        f"[Mac]({release_url}/download/{macos_en_doc_tag}/wx-mini-video-{version}-macos-universal-unsigned.zip)\n",
        encoding="utf-8",
    )
    (root / "CHANGELOG.md").write_text(
        f"# 更新日志\n\n## {tag} (2026-12-03)\n\n- 中文变更记录。\n",
        encoding="utf-8",
    )
    (root / "CHANGELOG.en.md").write_text(
        f"# Changelog\n\n## {tag} (2026-12-03)\n\n- English release entry.\n",
        encoding="utf-8",
    )

    (root / "scripts/ffmpeg").mkdir(parents=True, exist_ok=True)
    baseline = {
        "baseline_tag": "v0.3.0",
        "repository": "MuZiJin701/wx-mini-video",
        "windows": {
            "archive": "wx-mini-video-windows-amd64.zip",
            "files": {
                "ffmpeg/ffmpeg.exe": {"output": "ffmpeg.exe", "sha256": _sha256(b"win-ffmpeg")},
                "ffmpeg/LICENSE.txt": {"output": "LICENSE.txt", "sha256": _sha256(b"win-lic")},
            },
        },
        "macos": {
            "archive": "wx-mini-video-macos-universal-unsigned.zip",
            "files": {
                "wx-mini-video-macos/ffmpeg/ffmpeg-amd64": {"output": "ffmpeg-amd64", "sha256": _sha256(b"mac-amd64"), "executable": True},
                "wx-mini-video-macos/ffmpeg/ffmpeg-arm64": {"output": "ffmpeg-arm64", "sha256": _sha256(b"mac-arm64"), "executable": True},
                "wx-mini-video-macos/ffmpeg/LICENSE.txt": {"output": "LICENSE.txt", "sha256": _sha256(b"mac-lic")},
            },
        },
        "corresponding_sources": {
            "windows-amd64": "corresponding-source-windows-amd64.tar.gz",
            "darwin-amd64": "corresponding-source-darwin-amd64.tar.gz",
            "darwin-arm64": "corresponding-source-darwin-arm64.tar.gz",
        },
    }
    (root / "scripts/ffmpeg/release-ffmpeg-baseline.json").write_text(json.dumps(baseline), encoding="utf-8")

    sources = {}
    for plat, filename in baseline["corresponding_sources"].items():
        sources[plat] = {
            "binary_archive_sha256": _sha256(f"bin-{plat}".encode()),
            "source_url": f"https://github.com/MuZiJin701/wx-mini-video/releases/download/{source_tag}/{filename}",
            "source_sha256": _sha256(f"src-{plat}".encode()),
            "reviewed": True,
        }
    (root / "scripts/ffmpeg/ffmpeg-corresponding-sources.json").write_text(json.dumps(sources), encoding="utf-8")


class ReleaseToolTests(unittest.TestCase):
    def test_guard_accepts_consistent_release_state(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            release_tool.run_guard(root, "v0.3.1")

    def test_guard_accepts_latest_release_links_and_rejects_stale_direct_links(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            release_url = "https://github.com/MuZiJin701/wx-mini-video/releases"
            latest = f"[Download]({release_url}/latest)\n"
            for name in ("README.md", "README.en.md", "docs/macos-usage.md", "docs/macos-usage.en.md"):
                (root / name).write_text(latest, encoding="utf-8")
            release_tool.run_guard(root, "v0.3.1")

            (root / "README.en.md").write_text(
                latest + f"[Windows]({release_url}/download/v0.3.1/wx-mini-video-windows-amd64.zip)\n",
                encoding="utf-8",
            )
            with self.assertRaisesRegex(ValueError, "README.en.md"):
                release_tool.run_guard(root, "v0.3.1")

    def test_guard_rejects_mismatches(self):
        cases = [
            ("bad_tag", "0.3.1", {}),
            ("app_ver_mismatch", "v0.3.1", {"app_ver": "v0.3.0"}),
            ("source_url_mismatch", "v0.3.1", {"source_tag": "v0.3.0"}),
            ("readme_link_mismatch", "v0.3.1", {"readme_tag": "v0.3.0"}),
            ("macos_doc_mismatch", "v0.3.1", {"macos_doc_tag": "v0.3.0"}),
            ("macos_en_doc_mismatch", "v0.3.1", {"macos_en_doc_tag": "v0.3.0"}),
        ]
        for name, tag, kwargs in cases:
            with self.subTest(name=name):
                with tempfile.TemporaryDirectory() as tmp:
                    root = pathlib.Path(tmp)
                    _create_repo_fixture(root, "v0.3.1", **kwargs)
                    with self.assertRaises(ValueError):
                        release_tool.run_guard(root, tag)

    def test_fetch_ffmpeg_verifies_sha256_and_rejects_tampering(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            archive = root / "win.zip"
            with zipfile.ZipFile(archive, "w") as zf:
                zf.writestr("ffmpeg/ffmpeg.exe", b"win-ffmpeg")
                zf.writestr("ffmpeg/LICENSE.txt", b"win-lic")

            out = root / "out"
            release_tool.run_fetch_ffmpeg(root, "windows", out, archive_file=archive)
            self.assertEqual((out / "ffmpeg.exe").read_bytes(), b"win-ffmpeg")
            self.assertEqual((out / "LICENSE.txt").read_bytes(), b"win-lic")

            tampered = root / "tampered.zip"
            with zipfile.ZipFile(tampered, "w") as zf:
                zf.writestr("ffmpeg/ffmpeg.exe", b"evil")
                zf.writestr("ffmpeg/LICENSE.txt", b"win-lic")
            with self.assertRaises(ValueError):
                release_tool.run_fetch_ffmpeg(root, "windows", root / "out2", archive_file=tampered)

    def test_fetch_sources_and_write_sha256sums(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            src_dir = root / "src"
            src_dir.mkdir()
            for plat in ("windows-amd64", "darwin-amd64", "darwin-arm64"):
                (src_dir / f"corresponding-source-{plat}.tar.gz").write_bytes(f"src-{plat}".encode())

            release_files = root / "release-files"
            release_tool.run_fetch_sources(root, release_files, source_dir=src_dir)
            windows_zip = "wx-mini-video-0.3.1-windows-x86_64.zip"
            macos_zip = "wx-mini-video-0.3.1-macos-universal-unsigned.zip"
            (release_files / windows_zip).write_bytes(b"win-zip")
            (release_files / macos_zip).write_bytes(b"mac-zip")

            sums_path = release_tool.run_write_sha256sums(release_files, "v0.3.1")
            lines = sums_path.read_text(encoding="utf-8").strip().splitlines()
            self.assertEqual(len(lines), 5)
            self.assertIn(f"{_sha256(b'win-zip')}  {windows_zip}", lines)
            self.assertIn(f"{_sha256(b'mac-zip')}  {macos_zip}", lines)

            (src_dir / "corresponding-source-windows-amd64.tar.gz").write_bytes(b"corrupt")
            with self.assertRaises(ValueError):
                release_tool.run_fetch_sources(root, root / "release-files-bad", source_dir=src_dir)

    def test_extract_notes_returns_bilingual_body_and_rejects_invalid(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            (root / "CHANGELOG.md").write_text(
                "# 更新日志\n\n## [Unreleased]\n\n- 未发布\n\n## v0.3.1 (2026-12-03)\n\n- 中文条目\n\n## v0.3.0 (2026-12-02)\n\n- 旧版本\n",
                encoding="utf-8",
            )
            (root / "CHANGELOG.en.md").write_text(
                "# Changelog\n\n## [Unreleased]\n\n- Pending\n\n## v0.3.1 (2026-12-03)\n\n- English entry\n\n## v0.3.0 (2026-12-02)\n\n- Older\n",
                encoding="utf-8",
            )
            out = root / "notes.md"
            notes = release_tool.run_extract_notes(root, "v0.3.1", out)
            self.assertEqual(
                notes,
                "## 更新内容\n\n- 中文条目\n\n---\n\n## What's Changed\n\n- English entry\n",
            )
            self.assertEqual(out.read_text(encoding="utf-8"), notes)

            with self.assertRaises(ValueError):
                release_tool.extract_release_notes(root, "v9.9.9")

            (root / "CHANGELOG.md").write_text(
                "# 更新日志\n\n## v0.3.1 (2026-12-03)\n\n## v0.3.0 (2026-12-02)\n\n- 旧版本\n",
                encoding="utf-8",
            )
            with self.assertRaises(ValueError):
                release_tool.extract_changelog_section(root / "CHANGELOG.md", "v0.3.1")


if __name__ == "__main__":
    unittest.main()
