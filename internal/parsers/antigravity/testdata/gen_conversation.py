"""Write the conversation database the antigravity package's tests read.

Run from this directory with any Python 3: `python3 -I gen_conversation.py`.

- undecodable.db: a conversation whose one step decodes, whose trajectory
  metadata blob does not, and whose gen_metadata holds two rows that do
  not decode and one empty row.
- damaged_field.db: a conversation whose one step holds a prompt and, beside
  it, a metadata message whose own bytes end inside a varint.
"""

import os
import sqlite3

NAME = "undecodable.db"
DAMAGED_NAME = "damaged_field.db"
# A field tag that claims more varint bytes than the blob holds.
BROKEN = b"\x0a\xff\xff\xff"
# A Step holding a user_input (field 19) with the query "good prompt", then a
# metadata (field 5) message that is a tag followed by a cut-off varint.
DAMAGED_STEP = b"\x9a\x01\x0d\x0a\x0bgood prompt" + b"\x2a\x04" + BROKEN


def write_undecodable() -> None:
    """Write undecodable.db afresh."""
    if os.path.exists(NAME):
        os.remove(NAME)
    connection = sqlite3.connect(NAME)
    connection.execute(
        "CREATE TABLE steps (idx INTEGER, step_type INTEGER, status INTEGER, metadata BLOB,"
        " step_payload BLOB)"
    )
    connection.execute("INSERT INTO steps VALUES (1, 0, 3, NULL, NULL)")
    connection.execute("CREATE TABLE trajectory_metadata_blob (data BLOB)")
    connection.execute("INSERT INTO trajectory_metadata_blob VALUES (?)", (BROKEN,))
    connection.execute("CREATE TABLE gen_metadata (data BLOB)")
    for data in (BROKEN, BROKEN, b""):
        connection.execute("INSERT INTO gen_metadata VALUES (?)", (data,))
    connection.commit()
    connection.execute("VACUUM")
    connection.close()


def write_damaged_field() -> None:
    """Write damaged_field.db afresh."""
    if os.path.exists(DAMAGED_NAME):
        os.remove(DAMAGED_NAME)
    connection = sqlite3.connect(DAMAGED_NAME)
    connection.execute(
        "CREATE TABLE steps (idx INTEGER, step_type INTEGER, status INTEGER, metadata BLOB,"
        " step_payload BLOB)"
    )
    connection.execute("INSERT INTO steps VALUES (1, 0, 3, NULL, ?)", (DAMAGED_STEP,))
    connection.commit()
    connection.execute("VACUUM")
    connection.close()


def main() -> None:
    """Write both databases afresh."""
    write_undecodable()
    write_damaged_field()


if __name__ == "__main__":
    main()
