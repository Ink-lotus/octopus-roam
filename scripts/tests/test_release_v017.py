"""Synthetic entry/retention contracts; these are not product acceptance."""
import argparse
import copy
from contextlib import closing
import hashlib
import importlib.util
import json
from pathlib import Path
import sqlite3
import sys
import tempfile
import unittest
from unittest.mock import patch

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts/acceptance/backup"))
spec = importlib.util.spec_from_file_location("v017_product_contract", ROOT / "scripts/acceptance/backup/product_v017.py")
product = importlib.util.module_from_spec(spec)
spec.loader.exec_module(product)
sys.path.pop(0)


class ParametersTests(unittest.TestCase):
    def args(self, root):
        return argparse.Namespace(version="v0.1.7", commit="a" * 40, artifact_sha="b" * 64,
            materials_sha="c" * 64, previous_manifest_sha=product.PREVIOUS_MANIFEST,
            repository=root / "source", candidate=root / "candidate", previous_retention=root / "retained",
            fixtures=root / "fixtures", output=root / "new-output", validate_only=True,
            allow_isolated_write=False, hold_for_browser=False,
            platform="windows" if sys.platform == "win32" else "docker",
            image="sha256:" + "d" * 64, previous_image="sha256:" + "e" * 64)

    def test_validate_parameters_never_creates_output(self):
        with tempfile.TemporaryDirectory() as tmp:
            args = self.args(Path(tmp))
            product.validate_parameters(args)
            self.assertFalse(args.output.exists())

    def test_missing_identity_permission_or_overlapping_output_is_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            args = self.args(Path(tmp))
            for field, value in [("version", "v0.1.6"), ("version", "v0.1.7-rc.1"),
                                 ("commit", "a" * 7), ("artifact_sha", ""),
                                 ("previous_manifest_sha", "f" * 64), ("validate_only", False)]:
                bad = copy.copy(args)
                setattr(bad, field, value)
                with self.subTest(field=field, value=value), self.assertRaises(AssertionError):
                    product.validate_parameters(bad)
            for protected in (args.repository, args.candidate, args.previous_retention, args.fixtures):
                for value in (protected, protected / "new", Path(tmp)):
                    with self.subTest(path=value), self.assertRaises(AssertionError):
                        product.validate_parameters(argparse.Namespace(**{**vars(args), "output": value}))
            args.output.mkdir()
            with self.assertRaisesRegex(AssertionError, "new"):
                product.validate_parameters(args)

    def test_floating_docker_id_is_rejected(self):
        with self.assertRaisesRegex(AssertionError, "immutable"):
            product.immutable_image("ghcr.io/ink-lotus/octopus-roam:v0.1.6")

    def test_parser_requires_version_and_previous_retention(self):
        with self.assertRaises(SystemExit):
            product.parser().parse_args([])
        self.assertEqual(product.PREVIOUS_COMMIT, "e3418d55c787a7e67b4579380876fa5d512d31e2")
        self.assertEqual(product.PREVIOUS_MANIFEST, "c6643a4919d71910119b29fafc2e3191611bfe83111e5f13632b53741cc7eb80")


class RetentionTests(unittest.TestCase):
    def fixture(self, root):
        files = {
            "delivery/BUILD.json": json.dumps({"version": "v0.1.6", "commit": product.PREVIOUS_COMMIT}).encode(),
            "delivery/SHA256SUMS": b"synthetic inventory",
            "delivery/IMAGE-MANIFEST.json": json.dumps({"amd64": {"image_tar_sha256": hashlib.sha256(b"synthetic image").hexdigest()}}).encode(),
            "delivery/RELEASE-NOTES.md": b"synthetic old notes",
            "delivery/MATERIALS.json": b"synthetic old materials",
            "delivery/octopus-roam-windows-amd64.zip": b"synthetic nonexecutable archive",
            "images/amd64.tar": b"synthetic image",
        }
        for name, raw in files.items():
            path = root / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(raw)
        manifest = {"version": "v0.1.6", "commit": product.PREVIOUS_COMMIT,
                    "files": {name: hashlib.sha256(raw).hexdigest() for name, raw in files.items()}}
        (root / "artifact.json").write_text(json.dumps(manifest), encoding="utf-8")
        return product.sha(root / "artifact.json")

    def test_verified_retention_does_not_require_removed_outer_layout(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            checksum = self.fixture(root)
            # The only positive override is confined to this synthetic unit test.
            with patch.object(product, "PREVIOUS_MANIFEST", checksum):
                for platform in ("windows", "docker"):
                    product.verify_previous(root, checksum, platform)
            self.assertFalse((root / "build.json").exists())
            self.assertFalse((root / "archives").exists())
            self.assertFalse((root / "bin").exists())

    def test_unreviewed_or_modified_retained_files_fail_closed(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            checksum = self.fixture(root)
            with self.assertRaisesRegex(AssertionError, "manifest"):
                product.verify_previous(root, checksum, "windows")
            with patch.object(product, "PREVIOUS_MANIFEST", checksum):
                for name, platform in (("delivery/BUILD.json", "windows"),
                                       ("delivery/octopus-roam-windows-amd64.zip", "windows"),
                                       ("images/amd64.tar", "docker")):
                    path = root / name
                    before = path.read_bytes()
                    path.write_bytes(before + b"altered")
                    with self.subTest(name=name), self.assertRaisesRegex(AssertionError, "file differs"):
                        product.verify_previous(root, checksum, platform)
                    path.write_bytes(before)


class UpgradeComparisonTests(unittest.TestCase):
    def create(self, path):
        with closing(sqlite3.connect(path)) as conn, conn:
            conn.execute("CREATE TABLE channels (id INTEGER PRIMARY KEY, base_url TEXT, allowed_protocols INTEGER)")
            conn.execute("INSERT INTO channels VALUES (1, 'http://127.0.0.1:1/v1', 14)")

    def test_default_false_column_is_allowed_but_data_changes_are_detected(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "fixture.db"
            self.create(path)
            before = product.upgrade_database_state(path)
            with closing(sqlite3.connect(path)) as conn, conn:
                conn.execute("ALTER TABLE channels ADD COLUMN merge_v1_path INTEGER NOT NULL DEFAULT 0")
            self.assertEqual(product.upgrade_database_state(path), before)
            with closing(sqlite3.connect(path)) as conn, conn:
                conn.execute("UPDATE channels SET allowed_protocols = 30")
            self.assertNotEqual(product.upgrade_database_state(path), before)
            with closing(sqlite3.connect(path)) as conn, conn:
                conn.execute("UPDATE channels SET merge_v1_path = 1")
            with self.assertRaisesRegex(AssertionError, "path merging"):
                product.upgrade_database_state(path)

    def test_unexpected_schema_column_is_not_hidden(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "fixture.db"
            self.create(path)
            before = product.upgrade_database_state(path)
            with closing(sqlite3.connect(path)) as conn, conn:
                conn.execute("ALTER TABLE channels ADD COLUMN unexpected TEXT")
            self.assertNotEqual(product.upgrade_database_state(path), before)


class ExportBoundaryTests(unittest.TestCase):
    def test_maximum_required_version_wins(self):
        value = {"channels": [{"allowed_protocols": 2, "merge_v1_path": False, "cooldown_rules": []}], "channel_grants": [{"protocols": 2}]}
        self.assertEqual(product.export_version(value), 1004)
        value["stats_hourly_archives"] = [{"format": 2}]
        self.assertEqual(product.export_version(value), 1005)
        value["channels"][0]["cooldown_rules"] = [{"scope": "key"}]
        self.assertEqual(product.export_version(value), 1006)
        value["channels"][0]["merge_v1_path"] = True
        self.assertEqual(product.export_version(value), 1007)
        for collection, field in (("channels", "allowed_protocols"), ("channel_grants", "protocols")):
            row = copy.deepcopy(value)
            row[collection][0][field] |= 16
            self.assertEqual(product.export_version(row), 1008)


if __name__ == "__main__":
    unittest.main()
