package main

import (
"database/sql"
"fmt"
"strings"
)

// rapikanHP: 0812... / +62812... / "0812 3456" -> 62812...
func rapikanHP(s string) string {
s = strings.NewReplacer(" ", "", "-", "", "+", "").Replace(s)
if strings.HasPrefix(s, "0") {
s = "62" + s[1:]
}
return s
}

// rapikanUID: hapus spasi/pemisah dan jadikan huruf besar
func rapikanUID(s string) string {
s = strings.NewReplacer(" ", "", ":", "", "-", "").Replace(strings.TrimSpace(s))
return strings.ToUpper(s)
}

func validasiUID(uid string) error {
if len(uid) != 8 && len(uid) != 14 && len(uid) != 20 {
return fmt.Errorf("panjang UID harus 8 (4-byte) atau 14 (7-byte) karakter hex, dapat %d", len(uid))
}
for i := 0; i < len(uid); i++ {
c := uid[i]
if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
return fmt.Errorf("UID harus karakter hex 0-9 atau A-F")
}
}
if len(uid) == 8 && strings.HasPrefix(uid, "08") {
return fmt.Errorf("UID 4-byte awalan 08 adalah UID acak (e-KTP/random UID), tidak bisa dipakai absen")
}
return nil
}

// jalankanPerintah: true kalau args adalah subcommand (server tidak perlu jalan)
func jalankanPerintah(db *sql.DB, args []string) bool {
if len(args) < 2 {
return false
}
switch args[1] {
case "tambah":
// ./run.sh tambah "Nama" KELAS JURUSAN [no_hp]
if len(args) < 5 {
fmt.Println(`pakai: tambah "Nama" KELAS JURUSAN [no_hp]`)
return true
}
var hp any
if len(args) >= 6 {
hp = rapikanHP(args[5])
}
_, err := db.Exec(`INSERT INTO siswa (uid, nama, kelas, jurusan, no_hp) VALUES (NULL, ?, ?, ?, ?)`,
strings.TrimSpace(args[2]), strings.TrimSpace(args[3]), strings.TrimSpace(args[4]), hp)
if err != nil {
fmt.Println("gagal:", err)
} else {
fmt.Println("siswa ditambah:", args[2])
}
return true

case "set-uid":
// ./run.sh set-uid "Nama" UID_HEX
if len(args) < 4 {
fmt.Println(`pakai: set-uid "Nama" UID_HEX`)
return true
}
uid := rapikanUID(args[3])
if err := validasiUID(uid); err != nil {
fmt.Println("UID ditolak:", err)
return true
}
res, err := db.Exec(`UPDATE siswa SET uid = ? WHERE LOWER(TRIM(nama)) = LOWER(TRIM(?))`, uid, args[2])
if err != nil {
if strings.Contains(err.Error(), "UNIQUE") {
fmt.Println("gagal: UID sudah dipakai siswa lain")
} else {
fmt.Println("gagal:", err)
}
return true
}
n, _ := res.RowsAffected()
if n == 0 {
fmt.Println("gagal: nama tidak ditemukan (cek ./run.sh daftar)")
} else {
fmt.Printf("UID %s tersimpan untuk %s\n", uid, args[2])
}
return true

case "daftar":
rows, err := db.Query(`SELECT id, nama, kelas, jurusan, COALESCE(uid,'-'), CASE WHEN no_hp IS NULL OR no_hp='' THEN '-' ELSE 'ada' END FROM siswa ORDER BY id`)
if err != nil {
fmt.Println("gagal:", err)
return true
}
defer rows.Close()
fmt.Println("id | nama | kelas | jurusan | uid | no_hp")
for rows.Next() {
var id int
var a, b, c, d, e string
rows.Scan(&id, &a, &b, &c, &d, &e)
fmt.Printf("%d | %s | %s | %s | %s | %s\n", id, a, b, c, d, e)
}
return true

case "hapus-tes":
db.Exec(`DELETE FROM absensi WHERE siswa_id IN (SELECT id FROM siswa WHERE uid LIKE 'TEST%')`)
res, _ := db.Exec(`DELETE FROM siswa WHERE uid LIKE 'TEST%'`)
n, _ := res.RowsAffected()
fmt.Println("data tes dihapus:", n)
return true
}
return false
}
