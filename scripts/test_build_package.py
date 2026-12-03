"""Tests for promoting only verified artifacts, never old user files."""
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest
from unittest.mock import patch

from build_package import check_existing_output, promote, write_checksum

OLD = "wx-mini-video-0.0.0-windows-x86_64.zip"
NEW = "wx-mini-video-1.0.0-windows-x86_64.zip"


class PromoteTests(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.stage, self.output = self.root / "stage", self.root / "dist"
        self.stage.mkdir()
        self.output.mkdir()
        (self.output / OLD).write_bytes(b"old package")
        archive = self.stage / NEW
        archive.write_bytes(b"new package")
        write_checksum(self.stage, archive)

    def test_clean_replacement(self):
        promote(self.stage, self.output)
        self.assertEqual({p.name for p in self.output.iterdir()}, {NEW, "SHA256SUMS.txt"})
        self.assertIn(NEW, (self.output / "SHA256SUMS.txt").read_text(encoding="ascii"))

    def test_preserve_nested_portable_data(self):
        data = self.output / "old-portable" / "data"
        data.mkdir(parents=True)
        marker = data / "user-data"
        marker.write_bytes(b"preserve data")
        with self.assertRaisesRegex(ValueError, "非标准产物"):
            promote(self.stage, self.output)
        self.assertEqual(marker.read_bytes(), b"preserve data")
        self.assertTrue((self.output / OLD).is_file())

    def test_refuse_unrecognized_file(self):
        (self.output / "notes.txt").write_bytes(b"user notes")
        with self.assertRaisesRegex(ValueError, "非标准产物"):
            check_existing_output(self.output)

    def test_restore_previous_output_after_failed_rename(self):
        rename = Path.rename

        def fail_stage_move(source, target):
            if source == self.stage:
                raise OSError("simulated promotion failure")
            return rename(source, target)

        with patch.object(Path, "rename", fail_stage_move):
            with self.assertRaisesRegex(OSError, "simulated promotion failure"):
                promote(self.stage, self.output)
        self.assertEqual((self.output / OLD).read_bytes(), b"old package")
        self.assertEqual(set(self.root.iterdir()), {self.stage, self.output})
