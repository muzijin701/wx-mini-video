import hashlib
import json
import pathlib
import tempfile
import unittest
import zipfile

from build.release import release_tool


def _sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def _create_repo_fixture(root: pathlib.Path, tag: str = "v0.3.1", *, app_ver: str | None = None,
                         changelog: str | None = None, source_tag: str | None = None,
                         readme_tag: str | None = None, macos_doc_tag: str | None = None) -> None:
    app_ver = app_ver or tag
    source_tag = source_tag or tag
    readme_tag = readme_tag or tag
    macos_doc_tag = macos_doc_tag or tag

    (root / "main.go").write_text(f'package main\n\nvar AppVer = "{app_ver}"\n', encoding="utf-8")
    if changelog is None:
        changelog = (
            "# 版本变更\n\n"
            f"## {tag} · 2026-12-03\n\n"
            "- 优化代理稳定性。\n"
            "- 修复若干交互问题。\n\n"
            "## v0.3.0 · 2026-12-02\n\n"
            "- 上个版本内容。\n"
        )
    (root / "CHANGELOG.md").write_text(changelog, encoding="utf-8")
    (root / "README.md").write_text(
        f"[Windows](https://github.com/muzijin701/wx-mini-video/releases/download/{readme_tag}/wx-mini-video-windows-amd64.zip)\n"
        f"[Mac](https://github.com/muzijin701/wx-mini-video/releases/download/{readme_tag}/wx-mini-video-macos-universal-unsigned.zip)\n",
        encoding="utf-8",
    )
    (root / "README.en.md").write_text(
        f"[Windows](https://github.com/muzijin701/wx-mini-video/releases/download/{readme_tag}/wx-mini-video-windows-amd64.zip)\n"
        f"[Mac](https://github.com/muzijin701/wx-mini-video/releases/download/{readme_tag}/wx-mini-video-macos-universal-unsigned.zip)\n",
        encoding="utf-8",
    )
    (root / "docs").mkdir(parents=True, exist_ok=True)
    (root / "docs/macos-usage.md").write_text(
        f"[Mac](https://github.com/MuZiJin701/wx-mini-video/releases/download/{macos_doc_tag}/wx-mini-video-macos-universal-unsigned.zip)\n",
        encoding="utf-8",
    )

    (root / "build/ffmpeg").mkdir(parents=True, exist_ok=True)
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
    (root / "build/ffmpeg/release-ffmpeg-baseline.json").write_text(json.dumps(baseline), encoding="utf-8")

    sources = {}
    for plat, filename in baseline["corresponding_sources"].items():
        sources[plat] = {
            "binary_archive_sha256": _sha256(f"bin-{plat}".encode()),
            "source_url": f"https://github.com/MuZiJin701/wx-mini-video/releases/download/{source_tag}/{filename}",
            "source_sha256": _sha256(f"src-{plat}".encode()),
            "reviewed": True,
        }
    (root / "build/ffmpeg/ffmpeg-corresponding-sources.json").write_text(json.dumps(sources), encoding="utf-8")


class ReleaseToolTests(unittest.TestCase):
    def test_guard_accepts_consistent_release_state(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            release_tool.run_guard(root, "v0.3.1")

    def test_guard_rejects_mismatches(self):
        cases = [
            ("bad_tag", "0.3.1", {}),
            ("app_ver_mismatch", "v0.3.1", {"app_ver": "v0.3.0"}),
            ("missing_changelog", "v0.3.1", {"changelog": "# 版本变更\n\n## v0.3.0\n\n- old\n"}),
            ("empty_changelog_body", "v0.3.1", {"changelog": "## v0.3.1\n\n## v0.3.0\n\n- old\n"}),
            ("source_url_mismatch", "v0.3.1", {"source_tag": "v0.3.0"}),
            ("readme_link_mismatch", "v0.3.1", {"readme_tag": "v0.3.0"}),
            ("macos_doc_mismatch", "v0.3.1", {"macos_doc_tag": "v0.3.0"}),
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
            (release_files / release_tool.WINDOWS_ZIP).write_bytes(b"win-zip")
            (release_files / release_tool.MACOS_ZIP).write_bytes(b"mac-zip")

            sums_path = release_tool.run_write_sha256sums(release_files)
            lines = sums_path.read_text(encoding="utf-8").strip().splitlines()
            self.assertEqual(len(lines), 5)
            self.assertIn(f"{_sha256(b'win-zip')}  {release_tool.WINDOWS_ZIP}", lines)

            (src_dir / "corresponding-source-windows-amd64.tar.gz").write_bytes(b"corrupt")
            with self.assertRaises(ValueError):
                release_tool.run_fetch_sources(root, root / "release-files-bad", source_dir=src_dir)

    def test_render_notes_extracts_changelog_and_compare_link(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            _create_repo_fixture(root, "v0.3.1")
            out = root / "notes.md"
            release_tool.run_render_notes(
                root, "v0.3.1", "MuZiJin701/wx-mini-video", out,
                run_url="https://github.com/MuZiJin701/wx-mini-video/actions/runs/123",
            )
            text = out.read_text(encoding="utf-8")
            self.assertIn("- 优化代理稳定性。", text)
            self.assertNotIn("上个版本内容", text)
            self.assertIn("releases/download/v0.3.1/SHA256SUMS.txt", text)
            self.assertIn("compare/v0.3.0...v0.3.1", text)
            self.assertIn("actions/runs/123", text)


if __name__ == "__main__":
    unittest.main()
