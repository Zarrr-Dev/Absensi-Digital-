package main

import (
	"database/sql"
	"net/http"
	"time"
)

func rekapHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, 405, map[string]string{"error": "method tidak diizinkan"})
			return
		}
		tgl := r.URL.Query().Get("tanggal")
		if tgl == "" {
			tgl = time.Now().In(wib).Format("2006-01-02")
		}
		if _, err := time.Parse("2006-01-02", tgl); err != nil {
			writeJSON(w, 400, map[string]string{"error": "format tanggal harus YYYY-MM-DD"})
			return
		}
		rows, err := db.Query(`SELECT s.nama, s.kelas, s.jurusan, a.waktu, a.jenis
FROM absensi a JOIN siswa s ON s.id = a.siswa_id
WHERE substr(a.waktu, 1, 10) = ? ORDER BY a.waktu`, tgl)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": "db error"})
			return
		}
		defer rows.Close()
		list := []map[string]string{}
		for rows.Next() {
			var nama, kelas, jurusan, waktu, jenis string
			if rows.Scan(&nama, &kelas, &jurusan, &waktu, &jenis) != nil {
				continue
			}
			if len(waktu) >= 19 {
				waktu = waktu[11:19]
			}
			list = append(list, map[string]string{
				"nama": nama, "kelas": kelas, "jurusan": jurusan, "jenis": jenis, "waktu": waktu,
			})
		}
		writeJSON(w, 200, map[string]any{"tanggal": tgl, "jumlah": len(list), "absen": list})
	}
}
