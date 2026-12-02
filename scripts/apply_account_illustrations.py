#!/usr/bin/env python3
"""Install a bundle's illustrations on one account without changing its plan.

Only poses/animation are read from exercises.json. Exercise text and definitions
are resolved from the live account overlay or live shared library. Dry run is
the default; apply requires an exact account identity and an exclusive backup.
"""
import argparse
import datetime
import json
import os
from pathlib import Path
import re
import sqlite3

from apply_program_bundle import animation_poses, validate_strip


POSE_ID = re.compile(r"[a-z0-9][a-z0-9_-]{0,63}")


def load_media(folder):
    folder = Path(folder).resolve()
    docs = json.loads((folder / "exercises.json").read_text())
    if not docs or len({doc["id"] for doc in docs}) != len(docs):
        raise ValueError("Empty or duplicate exercise assignments")
    images = json.loads((folder / "images.json").read_text())
    by_id = {}
    for image in images:
        pose, sex = image["id"], image.get("sex", "m")
        path = (folder / image["file"]).resolve()
        if (not POSE_ID.fullmatch(pose) or sex not in {"m", "f"}
                or not path.is_relative_to(folder) or (pose, sex) in by_id):
            raise ValueError("Invalid image manifest")
        data = path.read_bytes()
        if not data.startswith(b"\x89PNG\r\n\x1a\n") or len(data) > 4 * 1024 * 1024:
            raise ValueError(f"Invalid PNG: {path}")
        by_id[pose, sex] = data
        image["data"] = data
    for doc in docs:
        poses = doc.get("poses")
        if (not isinstance(poses, list) or not 1 <= len(poses) <= 2
                or any(not isinstance(pose, str) or not POSE_ID.fullmatch(pose) for pose in poses)):
            raise ValueError(f"Invalid pose assignment: {doc['id']}")
        strips = animation_poses(doc)
        for pose in poses + strips:
            variants = [data for (image_id, _), data in by_id.items() if image_id == pose]
            if not variants:
                raise ValueError(f"Missing bundled image: {pose}")
            if pose in strips:
                for data in variants:
                    validate_strip(data, doc["animation"]["frames"])
    return docs, images


def install(connection, account, expected_name, expected_email, docs, images, backup_path=None, *, apply=False):
    connection.execute("BEGIN IMMEDIATE" if apply else "BEGIN")
    try:
        row = connection.execute(
            "SELECT id,name,email,program_json,custom_exercises FROM users WHERE id=?", (account,),
        ).fetchone()
        if row is None or row["name"] != expected_name or row["email"].lower() != expected_email.lower():
            raise ValueError("Target account does not match the expected identity")
        program = json.loads(row["program_json"])
        ids = {item["id"] for item in program.get("warmup", []) + program.get("cooldown", [])}
        for day in program["days"]:
            ids.update(item["id"] for key in ("items", "warmup", "cooldown") for item in day.get(key, []))
        current = json.loads(row["custom_exercises"] or "{}")
        for assignment in docs:
            exercise_id = assignment["id"]
            if exercise_id not in ids:
                raise ValueError(f"Exercise not in the live program: {exercise_id}")
            doc = current.get(exercise_id)
            if doc is None:
                base = connection.execute("SELECT doc FROM exercises WHERE id=?", (exercise_id,)).fetchone()
                if base is None:
                    raise ValueError(f"Existing exercise not found: {exercise_id}")
                doc = json.loads(base[0])
            doc["poses"] = list(assignment["poses"])
            if "animation" in assignment:
                doc["animation"] = assignment["animation"]
            else:
                doc.pop("animation", None)
            current[exercise_id] = doc
        for image in images:
            old = connection.execute("SELECT data FROM pose_images WHERE pose_id=? AND sex=?",
                                     (image["id"], image.get("sex", "m"))).fetchone()
            if old is not None and old[0] != image["data"]:
                raise ValueError(f"Existing pose differs: {image['id']}")
            if old is None and connection.execute(
                    "SELECT 1 FROM poses WHERE id=? UNION ALL SELECT 1 FROM pose_images WHERE pose_id=? LIMIT 1",
                    (image["id"], image["id"])).fetchone():
                # Adding a variant to an existing shared pose can change the
                # fallback image seen by other accounts. Only exact reruns may
                # reuse a pose ID; all new images require a new pose ID.
                raise ValueError(f"Existing pose ID requires a new image ID: {image['id']}")
        if not apply:
            connection.rollback()
            return len(docs)
        if backup_path is None:
            raise ValueError("Apply requires a backup path")
        backup = {"id": row["id"], "name": row["name"], "custom_exercises": row["custom_exercises"],
                  "saved_at": datetime.datetime.now(datetime.timezone.utc).isoformat()}
        fd = os.open(backup_path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)
        with os.fdopen(fd, "w") as file:
            json.dump(backup, file, ensure_ascii=False, indent=2)
            file.flush()
            os.fsync(file.fileno())
        for image in images:
            connection.execute("INSERT OR IGNORE INTO poses(id,kind,label) VALUES(?,?,?)",
                               (image["id"], image.get("kind", "floor"), image.get("label", image["id"])))
            connection.execute("INSERT OR IGNORE INTO pose_images(pose_id,sex,mime,data) VALUES(?,?,?,?)",
                               (image["id"], image.get("sex", "m"), "image/png", image["data"]))
        connection.execute("UPDATE users SET custom_exercises=? WHERE id=?",
                           (json.dumps(current, ensure_ascii=False), account))
        connection.commit()
        return len(docs)
    except Exception:
        connection.rollback()
        raise


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("bundle", type=Path)
    parser.add_argument("--db", type=Path, required=True)
    parser.add_argument("--account", type=int, required=True)
    parser.add_argument("--expected-name", required=True)
    parser.add_argument("--expected-email", required=True)
    parser.add_argument("--apply", action="store_true")
    parser.add_argument("--backup", type=Path)
    args = parser.parse_args()
    if args.apply and not args.backup:
        parser.error("--apply requires --backup")
    docs, images = load_media(args.bundle)
    mode = "rw" if args.apply else "ro"
    connection = sqlite3.connect(f"{args.db.resolve().as_uri()}?mode={mode}", uri=True, timeout=10)
    connection.row_factory = sqlite3.Row
    try:
        count = install(connection, args.account, args.expected_name, args.expected_email, docs, images,
                        args.backup, apply=args.apply)
        print(f"{'Installed' if args.apply else 'Validated'} {count} exercise illustrations, {len(images)} images")
    finally:
        connection.close()


if __name__ == "__main__":
    main()
