import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

import apply_account_illustrations as media


class AccountIllustrationTests(unittest.TestCase):
    def setUp(self):
        self.db = sqlite3.connect(":memory:")
        self.db.row_factory = sqlite3.Row
        self.db.executescript("""
            CREATE TABLE users(id INTEGER PRIMARY KEY,name TEXT,email TEXT,program_json TEXT,custom_exercises TEXT,position INTEGER,preferences TEXT);
            CREATE TABLE exercises(id TEXT PRIMARY KEY,doc TEXT);
            CREATE TABLE poses(id TEXT PRIMARY KEY,kind TEXT,label TEXT);
            CREATE TABLE pose_images(pose_id TEXT,sex TEXT,mime TEXT,data BLOB,PRIMARY KEY(pose_id,sex));
        """)
        self.program = json.dumps({"warmup": [{"id": "W01"}], "days": [{"items": [{"id": "P01"}]}]})
        self.base = {"id": "P01", "unit": "reps", "content": {"ru": {"name": "Live wording"}}, "poses": ["old"]}
        self.custom = {"W01": {"id": "W01", "unit": "seconds", "content": {"ru": {"name": "Personal wording"}},
                                 "animation": {"pose": "old-animation", "frames": 3, "kind": "movement"}}}
        self.db.execute("INSERT INTO users VALUES(9,'Target','target@example.test',?,?,124,'untouched')",
                        (self.program, json.dumps(self.custom)))
        self.db.execute("INSERT INTO users VALUES(10,'Other','other@example.test','{}','{}',7,'untouched')")
        self.db.execute("INSERT INTO exercises VALUES('P01',?)", (json.dumps(self.base),))
        self.db.commit()
        self.tmp = tempfile.TemporaryDirectory()
        self.backup = Path(self.tmp.name) / "backup.json"
        self.docs = [{"id": "W01", "poses": ["new-warmup"]},
                     {"id": "P01", "poses": ["new-pushup"], "content": {"ru": {"name": "Stale bundle wording"}}}]
        self.images = [{"id": "new-warmup", "data": b"warmup"}, {"id": "new-pushup", "data": b"pushup"}]

    def tearDown(self):
        self.db.close()
        self.tmp.cleanup()

    def run_install(self, **kwargs):
        return media.install(self.db, 9, "Target", "target@example.test", self.docs, self.images, self.backup, **kwargs)

    def test_apply_resolves_live_docs_and_only_changes_target_media(self):
        before_other = tuple(self.db.execute("SELECT * FROM users WHERE id=10").fetchone())
        self.run_install(apply=True)
        target = self.db.execute("SELECT * FROM users WHERE id=9").fetchone()
        docs = json.loads(target["custom_exercises"])
        self.assertEqual(docs["P01"], self.base | {"poses": ["new-pushup"]})
        self.assertEqual(docs["W01"]["content"], self.custom["W01"]["content"])
        self.assertNotIn("animation", docs["W01"])
        self.assertEqual((target["program_json"], target["position"], target["preferences"]), (self.program, 124, "untouched"))
        self.assertEqual(tuple(self.db.execute("SELECT * FROM users WHERE id=10").fetchone()), before_other)
        self.assertEqual(json.loads(self.db.execute("SELECT doc FROM exercises WHERE id='P01'").fetchone()[0]), self.base)
        self.assertEqual(json.loads(self.backup.read_text())["custom_exercises"], json.dumps(self.custom))
        self.assertEqual(self.backup.stat().st_mode & 0o777, 0o600)

    def test_dry_run_leaves_database_and_backup_untouched(self):
        before = list(self.db.iterdump())
        self.assertEqual(self.run_install(), 2)
        self.assertEqual(list(self.db.iterdump()), before)
        self.assertFalse(self.backup.exists())

    def test_wrong_identity_rejected_before_backup(self):
        with self.assertRaisesRegex(ValueError, "identity"):
            media.install(self.db, 9, "Target", "wrong@example.test", self.docs, self.images, self.backup, apply=True)
        self.assertFalse(self.backup.exists())

    def test_exercise_outside_live_program_rejected(self):
        self.docs.append({"id": "P02", "poses": ["new-pushup"]})
        with self.assertRaisesRegex(ValueError, "live program"):
            self.run_install(apply=True)
        self.assertFalse(self.backup.exists())

    def test_immutable_image_collision_rolls_back(self):
        self.db.execute("INSERT INTO pose_images VALUES('new-pushup','m','image/png',?)", (b"previous",))
        self.db.commit()
        before = list(self.db.iterdump())
        with self.assertRaisesRegex(ValueError, "Existing pose differs"):
            self.run_install(apply=True)
        self.assertEqual(list(self.db.iterdump()), before)
        self.assertFalse(self.backup.exists())

    def test_new_variant_cannot_change_existing_shared_pose(self):
        self.db.execute("INSERT INTO poses VALUES('new-pushup','floor','Existing shared pose')")
        self.db.execute("INSERT INTO pose_images VALUES('new-pushup','f','image/png',?)", (b"female",))
        self.db.commit()
        before = list(self.db.iterdump())
        with self.assertRaisesRegex(ValueError, "Existing pose ID"):
            self.run_install(apply=True)
        self.assertEqual(list(self.db.iterdump()), before)
        self.assertFalse(self.backup.exists())

    def test_existing_empty_shared_pose_cannot_be_populated(self):
        self.db.execute("INSERT INTO poses VALUES('new-pushup','floor','Existing shared pose')")
        self.db.commit()
        before = list(self.db.iterdump())
        with self.assertRaisesRegex(ValueError, "Existing pose ID"):
            self.run_install(apply=True)
        self.assertEqual(list(self.db.iterdump()), before)
        self.assertFalse(self.backup.exists())

    def test_identical_existing_variant_is_safe_to_reuse(self):
        self.db.execute("INSERT INTO poses VALUES('new-pushup','floor','Existing shared pose')")
        self.db.execute("INSERT INTO pose_images VALUES('new-pushup','m','image/png',?)", (b"pushup",))
        self.db.commit()
        self.run_install(apply=True)
        self.assertEqual(self.db.execute("SELECT label FROM poses WHERE id='new-pushup'").fetchone()[0],
                         "Existing shared pose")
        self.assertEqual(self.db.execute("SELECT COUNT(*) FROM pose_images WHERE pose_id='new-pushup'").fetchone()[0], 1)

    def test_existing_backup_is_never_overwritten(self):
        self.backup.write_text("existing backup")
        before = list(self.db.iterdump())
        with self.assertRaises(FileExistsError):
            self.run_install(apply=True)
        self.assertEqual(list(self.db.iterdump()), before)
        self.assertEqual(self.backup.read_text(), "existing backup")


if __name__ == "__main__":
    unittest.main()
