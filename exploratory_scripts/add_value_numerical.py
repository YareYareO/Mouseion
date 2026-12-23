import sqlite3
from pathlib import Path

DB_PATH = Path(__file__).resolve().parent.parent / "assistant_db" / "yago4_6_values.db"
TABLES = ["birthDate", "deathDate", "floruit", "startDate", "endDate"]
COLUMN = "value_numerical"
YEAR = "[0-9][0-9][0-9][0-9]"


def convert_table(connection, table):
    columns = [row[1] for row in connection.execute(f'PRAGMA table_info("{table}")')]
    if COLUMN not in columns:
        connection.execute(f'ALTER TABLE "{table}" ADD COLUMN {COLUMN} INTEGER')
    connection.execute(
        f'''
        UPDATE "{table}" SET {COLUMN} = CASE
            WHEN value GLOB '-{YEAR}*' THEN CAST(substr(value, 1, 5) AS INTEGER)
            WHEN value GLOB '{YEAR}*' THEN CAST(substr(value, 1, 4) AS INTEGER)
        END
        '''
    )
    return connection.execute(
        f'SELECT count(*), count({COLUMN}) FROM "{table}"'
    ).fetchone()


def main():
    connection = sqlite3.connect(f"{DB_PATH.as_uri()}?mode=rw", uri=True, isolation_level=None)
    try:
        connection.execute("BEGIN IMMEDIATE")
        for table in TABLES:
            total, converted = convert_table(connection, table)
            print(f"{table}: {converted} of {total} rows converted")
        connection.execute("COMMIT")
    finally:
        connection.close()


if __name__ == "__main__":
    main()
