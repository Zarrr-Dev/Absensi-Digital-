package main

import (
	"database/sql"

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
	waktu    TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_absensi_siswa_waktu ON absensi(siswa_id, waktu);
`

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}
	return db, nil
}
