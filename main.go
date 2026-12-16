package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "absensi.db"
	}
	db, err := openDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if jalankanPerintah(db, os.Args) {
		return
	}

	if len(os.Args) == 4 && os.Args[1] == "set-uid" {
		res, err := db.Exec(`UPDATE siswa SET uid = ? WHERE nama = ?`,
			strings.ToUpper(os.Args[3]), os.Args[2])
		if err != nil {
			log.Fatal(err)
		}
		n, _ := res.RowsAffected()
		fmt.Println("baris diubah:", n)
		return
	}

	var n int
	db.QueryRow(`SELECT COUNT(*) FROM siswa`).Scan(&n)
	if n == 0 {
		_, err = db.Exec(`INSERT INTO siswa (uid, nama, kelas, jurusan, no_hp) VALUES
('TEST0001', 'Nazzar Ramadhan', 'XII', 'TKJ', '62851XXXXXXXX'),
('TEST0002', 'Ahlun Najarudin', 'XII', 'TKJ', NULL),
('TEST0003', 'Aditya Harun',    'XII', 'TKJ', NULL)`)
		if err != nil {
			log.Fatal(err)
		}
	}

	http.HandleFunc("/api/absen", requireKey(absenHandler(db)))
	http.HandleFunc("/api/rekap", requireKey(rekapHandler(db)))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("server jalan di :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
