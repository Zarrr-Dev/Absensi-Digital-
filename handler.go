package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

var wib = time.FixedZone("WIB", 7*3600)

type absenReq struct {
	UID string `json:"uid"`
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func absenHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method tidak diizinkan"})
			return
		}
		var req absenReq
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req)
		uid := strings.ToUpper(strings.TrimSpace(req.UID))
		if err != nil || uid == "" {
			writeJSON(w, 400, map[string]string{"error": "uid kosong"})
			return
		}

		var id int64
		var nama, kelas, jurusan string
		var noHP sql.NullString
		err = db.QueryRow(`SELECT id, nama, kelas, jurusan, no_hp FROM siswa WHERE uid = ?`, uid).
			Scan(&id, &nama, &kelas, &jurusan, &noHP)
		if err == sql.ErrNoRows {
			writeJSON(w, 404, map[string]string{"error": "kartu tidak terdaftar"})
			return
		}
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "db error"})
			return
		}

		now := time.Now().In(wib)
		hari := now.Format("2006-01-02")
		var sudah int
		db.QueryRow(`SELECT COUNT(*) FROM absensi WHERE siswa_id = ? AND substr(waktu, 1, 10) = ?`,
			id, hari).Scan(&sudah)
		if sudah > 0 {
			writeJSON(w, 409, map[string]string{
				"error": "sudah absen hari ini",
				"nama":  nama,
			})
			return
		}

		if _, err := db.Exec(`INSERT INTO absensi (siswa_id, waktu) VALUES (?, ?)`,
			id, now.Format(time.RFC3339)); err != nil {
			writeJSON(w, 500, map[string]string{"error": "gagal simpan absen"})
			return
		}
				go notifOrtu(nama, kelas, jurusan, noHP.String, now.Format("15:04"))
		
		writeJSON(w, 200, map[string]string{
			"nama": nama, "kelas": kelas, "jurusan": jurusan,
			"waktu": now.Format("15:04:05"),
		})
	}
}