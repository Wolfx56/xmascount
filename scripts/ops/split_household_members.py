#!/usr/bin/env python3
"""Split the three household accounts in the 2026 production database.

Dry-run by default. Pass --apply to modify the database after creating a
SQLite-consistent backup. Stop the application before applying the changes.
"""

from __future__ import annotations

import argparse
import sqlite3
import sys
import tempfile
from datetime import datetime
from pathlib import Path


# group member ID: (expected current name, lower-ID individual, other individual)
GROUPS = {
    6: ("IsaPat", 13, 14),  # Isabelle B + Patou
    7: ("Flore & Florent", 1, 3),  # Florent + Flore B
    10: ("Solène & Nathan", 4, 9),  # Solene Blandin + Nathan
}
EXPECTED_MEMBERS = {
    1: "Florent",
    3: "Flore B",
    4: "Solene Blandin",
    6: "IsaPat",
    7: "Flore & Florent",
    9: "Nathan",
    10: "Solène & Nathan",
    13: "Isabelle B",
    14: "Patou",
}


def connect(path: Path) -> sqlite3.Connection:
    db = sqlite3.connect(path, timeout=10, isolation_level=None)
    db.row_factory = sqlite3.Row
    db.execute("PRAGMA foreign_keys = ON")
    db.execute("PRAGMA busy_timeout = 10000")
    return db


def snapshot(source_path: Path, destination_path: Path) -> None:
    source = connect(source_path)
    destination = sqlite3.connect(destination_path)
    try:
        source.backup(destination)
    finally:
        destination.close()
        source.close()


def scalar(db: sqlite3.Connection, query: str, args: tuple = ()) -> int:
    return int(db.execute(query, args).fetchone()[0])


def validate_identity(db: sqlite3.Connection) -> None:
    versions = {
        row[0] for row in db.execute("SELECT version FROM schema_migrations")
    }
    if "0005_shared_payers_recipients.sql" not in versions:
        raise RuntimeError("La base doit avoir appliqué la migration 0005.")

    for member_id, expected_name in EXPECTED_MEMBERS.items():
        row = db.execute(
            "SELECT name FROM members WHERE id = ?", (member_id,)
        ).fetchone()
        if row is None or row["name"] != expected_name:
            actual = row["name"] if row is not None else "absent"
            raise RuntimeError(
                f"Membre {member_id}: attendu {expected_name!r}, trouvé {actual!r}; "
                "arrêt par sécurité."
            )

    for member_id in set(EXPECTED_MEMBERS) - set(GROUPS):
        active = scalar(db, "SELECT active FROM members WHERE id = ?", (member_id,))
        if active != 1:
            raise RuntimeError(f"Le membre cible {member_id} doit être actif.")

    for group_id in GROUPS:
        active = scalar(db, "SELECT active FROM members WHERE id = ?", (group_id,))
        if active != 1:
            raise RuntimeError(f"Le compte groupe {group_id} est déjà archivé.")


def group_reference_counts(db: sqlite3.Connection) -> dict[str, int]:
    ids = tuple(GROUPS)
    placeholders = ",".join("?" for _ in ids)
    return {
        "legacy_payer": scalar(
            db, f"SELECT count(*) FROM expenses WHERE payer_id IN ({placeholders})", ids
        ),
        "legacy_recipient": scalar(
            db,
            f"SELECT count(*) FROM expenses WHERE recipient_member_id IN ({placeholders})",
            ids,
        ),
        "payers": scalar(
            db, f"SELECT count(*) FROM expense_payers WHERE member_id IN ({placeholders})", ids
        ),
        "shares": scalar(
            db, f"SELECT count(*) FROM expense_shares WHERE member_id IN ({placeholders})", ids
        ),
        "recipients": scalar(
            db, f"SELECT count(*) FROM expense_recipients WHERE member_id IN ({placeholders})", ids
        ),
        "hidden": scalar(
            db, f"SELECT count(*) FROM expense_hidden_members WHERE member_id IN ({placeholders})", ids
        ),
    }


def transform(db: sqlite3.Connection, apply: bool) -> None:
    validate_identity(db)
    before = group_reference_counts(db)
    if not any(before.values()):
        raise RuntimeError("Aucune référence de groupe à convertir; la base semble déjà convertie.")
    if any(value == 0 for value in (before["payers"], before["shares"], before["recipients"])):
        raise RuntimeError(
            f"Références attendues manquantes avant conversion: {before}. Arrêt par sécurité."
        )
    if (
        before["legacy_payer"] != before["payers"]
        or before["legacy_recipient"] != before["recipients"]
    ):
        raise RuntimeError(
            "Les colonnes de compatibilité et les tables de relations divergent: "
            f"{before}. Arrêt par sécurité."
        )

    db.execute("BEGIN IMMEDIATE")
    try:
        db.execute(
            """CREATE TEMP TABLE household_split (
                group_id INTEGER PRIMARY KEY,
                first_member_id INTEGER NOT NULL,
                second_member_id INTEGER NOT NULL
            )"""
        )
        db.executemany(
            "INSERT INTO household_split VALUES (?, ?, ?)",
            [
                (group_id, first_id, second_id)
                for group_id, (_, first_id, second_id) in GROUPS.items()
            ],
        )

        # Split actual payments. The lower ID gets an odd cent.
        db.execute(
            """INSERT INTO expense_payers (expense_id, member_id, paid_cents)
               SELECT p.expense_id, h.first_member_id,
                      p.paid_cents / 2 + p.paid_cents % 2
               FROM expense_payers p
               JOIN household_split h ON h.group_id = p.member_id"""
        )
        db.execute(
            """INSERT INTO expense_payers (expense_id, member_id, paid_cents)
               SELECT p.expense_id, h.second_member_id, p.paid_cents / 2
               FROM expense_payers p
               JOIN household_split h ON h.group_id = p.member_id"""
        )
        db.execute(
            "DELETE FROM expense_payers WHERE member_id IN (SELECT group_id FROM household_split)"
        )
        db.execute(
            """UPDATE expenses
               SET payer_id = (
                   SELECT first_member_id FROM household_split
                   WHERE group_id = expenses.payer_id
               )
               WHERE payer_id IN (SELECT group_id FROM household_split)"""
        )

        # Split each household's share as well as its payments, preserving the
        # household total and assigning any odd cent to the lower member ID.
        db.execute(
            """INSERT INTO expense_shares (expense_id, member_id, share_cents)
               SELECT s.expense_id, h.first_member_id,
                      s.share_cents / 2 + s.share_cents % 2
               FROM expense_shares s
               JOIN household_split h ON h.group_id = s.member_id"""
        )
        db.execute(
            """INSERT INTO expense_shares (expense_id, member_id, share_cents)
               SELECT s.expense_id, h.second_member_id, s.share_cents / 2
               FROM expense_shares s
               JOIN household_split h ON h.group_id = s.member_id"""
        )
        db.execute(
            "DELETE FROM expense_shares WHERE member_id IN (SELECT group_id FROM household_split)"
        )

        # Expand household recipients to two individuals. Keep the legacy
        # primary-recipient column pointed at the lower member ID.
        db.execute(
            """INSERT OR IGNORE INTO expense_recipients (expense_id, member_id)
               SELECT r.expense_id, h.first_member_id
               FROM expense_recipients r
               JOIN household_split h ON h.group_id = r.member_id"""
        )
        db.execute(
            """INSERT OR IGNORE INTO expense_recipients (expense_id, member_id)
               SELECT r.expense_id, h.second_member_id
               FROM expense_recipients r
               JOIN household_split h ON h.group_id = r.member_id"""
        )
        db.execute(
            "DELETE FROM expense_recipients WHERE member_id IN (SELECT group_id FROM household_split)"
        )
        db.execute(
            """UPDATE expenses
               SET recipient_member_id = (
                   SELECT first_member_id FROM household_split
                   WHERE group_id = expenses.recipient_member_id
               )
               WHERE recipient_member_id IN (SELECT group_id FROM household_split)"""
        )

        # Expand explicit visibility rows, deduplicate, then remove redundant
        # hidden rows for recipients and people involved in the expense.
        db.execute(
            """INSERT OR IGNORE INTO expense_hidden_members (expense_id, member_id)
               SELECT h.expense_id, s.first_member_id
               FROM expense_hidden_members h
               JOIN household_split s ON s.group_id = h.member_id"""
        )
        db.execute(
            """INSERT OR IGNORE INTO expense_hidden_members (expense_id, member_id)
               SELECT h.expense_id, s.second_member_id
               FROM expense_hidden_members h
               JOIN household_split s ON s.group_id = h.member_id"""
        )
        db.execute(
            "DELETE FROM expense_hidden_members WHERE member_id IN (SELECT group_id FROM household_split)"
        )
        db.execute(
            """DELETE FROM expense_hidden_members AS h
               WHERE EXISTS (
                   SELECT 1 FROM expense_recipients r
                   WHERE r.expense_id = h.expense_id AND r.member_id = h.member_id
               )
               OR EXISTS (
                   SELECT 1 FROM expense_payers p
                   WHERE p.expense_id = h.expense_id AND p.member_id = h.member_id
               )
               OR EXISTS (
                   SELECT 1 FROM expense_shares s
                   WHERE s.expense_id = h.expense_id AND s.member_id = h.member_id
               )"""
        )

        db.execute(
            "UPDATE members SET active = 0 WHERE id IN (SELECT group_id FROM household_split)"
        )
        validate_result(db)
        after = group_reference_counts(db)
        if any(after.values()):
            raise RuntimeError(f"Des références de groupes subsistent: {after}")

        print(f"Références source: {before}")
        print(
            "Lignes après conversion: "
            f"payeurs={scalar(db, 'SELECT count(*) FROM expense_payers')}, "
            f"parts={scalar(db, 'SELECT count(*) FROM expense_shares')}, "
            f"destinataires={scalar(db, 'SELECT count(*) FROM expense_recipients')}"
        )
        print("Soldes après conversion (centimes):")
        for row in db.execute(
            """SELECT m.name, COALESCE(p.paid, 0) - COALESCE(s.owed, 0) AS balance
               FROM members m
               LEFT JOIN (
                   SELECT member_id, SUM(paid_cents) AS paid
                   FROM expense_payers GROUP BY member_id
               ) p ON p.member_id = m.id
               LEFT JOIN (
                   SELECT member_id, SUM(share_cents) AS owed
                   FROM expense_shares GROUP BY member_id
               ) s ON s.member_id = m.id
               WHERE COALESCE(p.paid, 0) != 0 OR COALESCE(s.owed, 0) != 0
               ORDER BY m.id"""
        ):
            print(f"  {row['name']}: {row['balance']}")

        if apply:
            db.execute("COMMIT")
        else:
            db.execute("ROLLBACK")
    except Exception:
        if db.in_transaction:
            db.execute("ROLLBACK")
        raise


def validate_result(db: sqlite3.Connection) -> None:
    payer_mismatches = scalar(
        db,
        """SELECT count(*) FROM expenses e
           WHERE COALESCE((SELECT SUM(paid_cents) FROM expense_payers p
                           WHERE p.expense_id = e.id), -1) != e.amount_cents""",
    )
    share_mismatches = scalar(
        db,
        """SELECT count(*) FROM expenses e
           WHERE COALESCE((SELECT SUM(share_cents) FROM expense_shares s
                           WHERE s.expense_id = e.id), -1) != e.amount_cents""",
    )
    if payer_mismatches or share_mismatches:
        raise RuntimeError(
            f"Invariants financiers invalides: payeurs={payer_mismatches}, "
            f"parts={share_mismatches} dépense(s)."
        )

    global_balance = scalar(
        db,
        """SELECT
             COALESCE((SELECT SUM(paid_cents) FROM expense_payers), 0)
             - COALESCE((SELECT SUM(share_cents) FROM expense_shares), 0)""",
    )
    if global_balance != 0:
        raise RuntimeError(f"La somme des soldes vaut {global_balance} centime(s), pas zéro.")

    hidden_conflicts = scalar(
        db,
        """SELECT count(*) FROM expense_hidden_members h
           WHERE EXISTS (SELECT 1 FROM expense_payers p
                         WHERE p.expense_id = h.expense_id AND p.member_id = h.member_id)
              OR EXISTS (SELECT 1 FROM expense_shares s
                         WHERE s.expense_id = h.expense_id AND s.member_id = h.member_id)""",
    )
    if hidden_conflicts:
        raise RuntimeError(f"{hidden_conflicts} personne(s) impliquée(s) sont encore masquées.")

    foreign_key_errors = list(db.execute("PRAGMA foreign_key_check"))
    if foreign_key_errors:
        raise RuntimeError(f"Échec du contrôle des clés étrangères: {foreign_key_errors[:3]}")


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("database", type=Path, help="fichier SQLite à convertir")
    parser.add_argument(
        "--apply",
        action="store_true",
        help="appliquer les changements (crée une sauvegarde cohérente au préalable)",
    )
    parser.add_argument(
        "--backup",
        type=Path,
        help="chemin de sauvegarde avant modification (défaut: voisin du fichier source)",
    )
    args = parser.parse_args()
    source_path = args.database.expanduser().resolve()
    if not source_path.is_file():
        parser.error(f"base introuvable: {source_path}")

    try:
        if args.apply:
            timestamp = datetime.now().strftime("%Y%m%d-%H%M%S")
            backup_path = (
                args.backup.expanduser().resolve()
                if args.backup
                else source_path.with_name(
                    f"{source_path.stem}.pre-household-split-{timestamp}{source_path.suffix}"
                )
            )
            if backup_path == source_path or backup_path.exists():
                raise RuntimeError(f"Chemin de sauvegarde invalide ou déjà présent: {backup_path}")
            snapshot(source_path, backup_path)
            print(f"Sauvegarde cohérente créée: {backup_path}")
            db = connect(source_path)
            try:
                transform(db, apply=True)
            finally:
                db.close()
            print("Conversion appliquée.")
        else:
            with tempfile.TemporaryDirectory(prefix="xmascount-household-dry-run-") as directory:
                simulated_db = Path(directory) / "simulation.db"
                snapshot(source_path, simulated_db)
                db = connect(simulated_db)
                try:
                    transform(db, apply=False)
                finally:
                    db.close()
            print("DRY-RUN: aucune modification apportée à la base source.")
    except (OSError, sqlite3.Error, RuntimeError) as error:
        print(f"Erreur: {error}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
