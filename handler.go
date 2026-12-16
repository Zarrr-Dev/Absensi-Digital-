package main

import (
"database/sql"
"encoding/json"
"log"
"net/http"
"os"
"strconv"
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

func minJedaMenit() int {
val := strings.TrimSpace(os.Getenv("MIN_JEDA_MENIT"))
if val == "" {
return 10
}
n, err := strconv.Atoi(val)
if err != nil || n < 0 {
return 10
}
return n
}

func pingHandler(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodGet {
writeJSON(w, 405, map[string]string{"error": "method tidak diizinkan"})
return
}
writeJSON(w, 200, map[string]any{
"ok":    true,
"waktu": time.Now().In(wib).Format("15:04:05"),
})
}

func absenHandler(db *sql.DB) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
writeJSON(w, 405, map[string]string{"error": "method tidak diizinkan"})
return
}
var req absenReq
err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req)
uid := rapikanUID(req.UID)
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
log.Printf("[TAP] kartu tidak terdaftar: uid=%s", uid)
writeJSON(w, 404, map[string]string{
"error": "kartu tidak terdaftar",
"uid":   uid,
})
return
}
if err != nil {
writeJSON(w, 500, map[string]string{"error": "db error"})
return
}

now := time.Now().In(wib)
hari := now.Format("2006-01-02")

rows, err := db.Query(`SELECT waktu FROM absensi WHERE siswa_id = ? AND substr(waktu, 1, 10) = ? ORDER BY id ASC`, id, hari)
if err != nil {
writeJSON(w, 500, map[string]string{"error": "db error"})
return
}
var riwayat []string
for rows.Next() {
var wkt string
if rows.Scan(&wkt) == nil {
riwayat = append(riwayat, wkt)
}
}
rows.Close()

if len(riwayat) >= 2 {
writeJSON(w, 409, map[string]string{
"error":   "sudah absen datang dan pulang hari ini",
"nama":    nama,
"kelas":   kelas,
"jurusan": jurusan,
})
return
}

jenis := "datang"
if len(riwayat) == 1 {
jenis = "pulang"
jeda := minJedaMenit()
if jeda > 0 {
if tPertama, err := time.Parse(time.RFC3339, riwayat[0]); err == nil {
lewat := now.Sub(tPertama)
batas := time.Duration(jeda) * time.Minute
if lewat < batas {
sisa := int((batas - lewat + time.Minute - 1) / time.Minute)
writeJSON(w, 429, map[string]string{
"error":      "sudah absen datang, tunggu jeda sebelum absen pulang",
"nama":       nama,
"kelas":      kelas,
"jurusan":    jurusan,
"sisa_menit": strconv.Itoa(sisa),
})
return
}
}
}
}

if _, err := db.Exec(`INSERT INTO absensi (siswa_id, waktu, jenis) VALUES (?, ?, ?)`,
id, now.Format(time.RFC3339), jenis); err != nil {
writeJSON(w, 500, map[string]string{"error": "gagal simpan absen"})
return
}
go notifOrtu(nama, kelas, jurusan, noHP.String, now.Format("15:04"), jenis)

writeJSON(w, 200, map[string]string{
"nama": nama, "kelas": kelas, "jurusan": jurusan,
"jenis": jenis,
"waktu": now.Format("15:04:05"),
})
}
}
