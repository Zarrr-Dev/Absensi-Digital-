package main

import (
"database/sql"
"strings"

_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS siswa (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    uid     TEXT UNIQUE,
    nama    TEXT NOT NULL,
    kelas   TEXT NOT NULL,
    jurusan TEXT NOT NULL,
    no_hp   TEXT
);
CREATE TABLE IF NOT EXISTS absensi (
    id       INTEGER PRIMARY KEY AUTOINCREMENT,
    siswa_id INTEGER NOT NULL REFERENCES siswa(id),
    waktu    TEXT NOT NULL,
    jenis    TEXT NOT NULL DEFAULT 'datang'
);
CREATE INDEX IF NOT EXISTS idx_absensi_siswa_waktu ON absensi(siswa_id, waktu);
`

func openDB(path string) (*sql.DB, error) {
db, err := sql.Open("sqlite", path)
if err != nil {
return nil, err
}
db.SetMaxOpenConns(1)
if _, err := db.Exec(`PRAGMA busy_timeout = 5000; PRAGMA journal_mode = WAL; PRAGMA foreign_keys = ON;`); err != nil {
return nil, err
}
if _, err := db.Exec(schema); err != nil {
return nil, err
}
if _, err := db.Exec(`ALTER TABLE absensi ADD COLUMN jenis TEXT NOT NULL DEFAULT 'datang'`); err != nil {
if !strings.Contains(err.Error(), "duplicate column name") {
return nil, err
}
}
return db, nil
}
