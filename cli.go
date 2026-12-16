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
			args[2], args[3], args[4], hp)
		if err != nil {
			fmt.Println("gagal:", err)
		} else {
			fmt.Println("siswa ditambah:", args[2])
		}
		return true
	case "daftar":
		rows, err := db.Query(`SELECT nama, kelas, jurusan, COALESCE(uid,'-'), CASE WHEN no_hp IS NULL OR no_hp='' THEN '-' ELSE 'ada' END FROM siswa ORDER BY id`)
		if err != nil {
			fmt.Println("gagal:", err)
			return true
		}
		defer rows.Close()
		fmt.Println("nama | kelas | jurusan | uid | no_hp")
		for rows.Next() {
			var a, b, c, d, e string
			rows.Scan(&a, &b, &c, &d, &e)
			fmt.Printf("%s | %s | %s | %s | %s\n", a, b, c, d, e)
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
